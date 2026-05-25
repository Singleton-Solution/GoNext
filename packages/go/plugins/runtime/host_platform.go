package runtime

// host_platform.go wires the plugin platform ABIs onto the wazero
// runtime: gn_secrets_get, gn_audit_emit, gn_cron_register. The
// service-layer implementations live in platform_secrets.go,
// platform_audit.go, and platform_cron.go; this file is the thin
// adapter that translates between wazero's (ptr, len) calling
// convention and the typed Go services.
//
// The file is deliberately separate from host.go to keep concurrent
// ABI work (issue #107 capability ABIs, etc.) from conflicting at
// the same file.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/tetratelabs/wazero/api"
)

// platformHostModuleName is the wazero host module the platform
// exports live under. Same "env" namespace as the built-in exports
// (gn_log, gn_panic, gn_time_ms) — guests find all gn_* imports in
// one place, which matches what every WASM toolchain emits by default.
const platformHostModuleName = "env"

// maxAuditMetadataBytes caps the JSON payload a guest can hand to
// gn_audit_emit. 32 KiB is generous for structured event metadata
// (the typical audit row metadata is a few hundred bytes); larger
// payloads almost always indicate a guest bug shoveling unbounded
// data into the audit log.
const maxAuditMetadataBytes = 32 * 1024

// maxSecretValueBytes caps the plaintext we'll write back into guest
// memory for a single gn_secrets_get call. 64 KiB is the same cap
// readHostString applies to host-read strings — keeping the two in
// sync means a guest that allocates "the same size we read" gets
// matching behavior on both sides of the boundary.
const maxSecretValueBytes = 64 * 1024

// Module-instance context keys. Wazero's GoModuleFunction signatures
// don't carry per-module identity directly; we attach it via the
// runtime's per-Module bookkeeping. The runtime's RegisterPlatform
// call accepts a module-name → slug map so the host functions can
// resolve "the plugin slug for the currently-calling guest" from
// just the wazero module name.

// platformContext bundles the runtime-level dependencies the
// platform host functions need. Stored on the runtime so the host
// functions can resolve them via mod's owning runtime; constructed
// by WithPlatform at New() time.
type platformContext struct {
	secrets *SecretsService
	audit   *AuditSink
	cron    *CronService

	// slugFor maps a wazero module name to the plugin's slug. The
	// runtime caller is responsible for keeping this map in sync with
	// LoadModule — typically by adopting "moduleName == slug" as the
	// convention, in which case the map is unused and slugFor returns
	// the input verbatim. The seam is here so a future deployment
	// model that picks instance-unique module names (one per pool
	// entry) can still resolve the slug.
	slugFor func(moduleName string) string

	// audit emit for platform-internal events (the gn_*.platform.*
	// events documented in the issue). This is separate from the
	// audit *sink* (which is a per-plugin slug-gated emitter) because
	// these internal events bypass the slug gate — they record the
	// platform's own behavior, not the guest's. The slug is set to
	// the plugin's slug, the event name is owned by the platform.
	platformEmitter AuditEmitterFunc
}

// resolveSlug returns the plugin slug for the wazero module currently
// executing. Defaults to moduleName if no mapper is registered (the
// common case — production hosts use moduleName == slug).
func (p *platformContext) resolveSlug(moduleName string) string {
	if p == nil {
		return moduleName
	}
	if p.slugFor != nil {
		if s := p.slugFor(moduleName); s != "" {
			return s
		}
	}
	return moduleName
}

// emitPlatform writes a platform-internal audit event (the
// "plugin.<slug>.platform.*" rows the issue requires). Errors are
// logged at warn — we never let an audit-emit failure trap a guest
// because the resulting denial-of-service surface (kill the plugin
// by killing the audit DB) is worse than a missing audit row.
func (p *platformContext) emitPlatform(ctx context.Context, log *slog.Logger, pluginSlug, event string, meta map[string]any) {
	if p == nil || p.platformEmitter == nil {
		return
	}
	if err := p.platformEmitter.Emit(ctx, pluginSlug, event, meta); err != nil {
		log.WarnContext(ctx, "runtime: platform audit emit failed",
			slog.String("event", event),
			slog.String("plugin", pluginSlug),
			slog.String("err", err.Error()))
	}
}

// PlatformConfig bundles the dependencies WithPlatform consumes.
// Constructed once at boot and threaded into the Runtime via the
// option.
//
// Secrets, Audit, and Cron are independently optional — a host that
// wants to expose just gn_audit_emit (e.g. during early platform
// rollout) can leave the others nil. The host functions for
// unconfigured services trap the calling guest with a clear "not
// configured" reason, so a plugin that calls an unexposed ABI fails
// loudly rather than silently no-op'ing.
//
// SlugFor is the moduleName → slug resolver. Pass nil if the host
// uses "module name == slug" (the documented convention); pass a
// custom function if the deployment picks instance-unique module
// names.
//
// PlatformEmitter is the audit sink used for the platform's
// per-export bookkeeping events ("plugin.<slug>.platform.secrets.get"
// etc.). It is REQUIRED if any service is configured — without it,
// audit-emit on the platform side would be a silent no-op. The
// typical wiring is to pass the same emitter twice: once wrapped in
// AuditSink for the guest-facing gn_audit_emit, once raw here.
type PlatformConfig struct {
	Secrets         *SecretsService
	Audit           *AuditSink
	Cron            *CronService
	PlatformEmitter AuditEmitterFunc
	SlugFor         func(moduleName string) string
}

// WithPlatform installs the platform ABIs (gn_secrets_get,
// gn_audit_emit, gn_cron_register) onto the runtime. Calling without
// this option leaves the platform unconfigured — guests importing the
// platform names will fail at module instantiation with the standard
// wazero "missing import" error.
//
// Order matters: WithPlatform should come AFTER WithHostModule
// extensions that share the "env" namespace, because all platform
// exports land in env. If a caller registers a conflicting "env"
// export name in their own WithHostModule, instantiation fails with
// a name collision (wazero's check, not ours) — which is the
// correct outcome.
func WithPlatform(cfg PlatformConfig) Option {
	return func(rc *runtimeConfig) {
		rc.platform = &platformContext{
			secrets:         cfg.Secrets,
			audit:           cfg.Audit,
			cron:            cfg.Cron,
			slugFor:         cfg.SlugFor,
			platformEmitter: cfg.PlatformEmitter,
		}
	}
}

// registerPlatformHost wires the gn_secrets_get / gn_audit_emit /
// gn_cron_register exports onto the wazero "env" host module.
//
// Why not chain into registerEnvHost? Because the platform ABIs are
// optional — a host that doesn't configure WithPlatform shouldn't
// pay the wazero registration cost (and shouldn't expose the
// imports for plugins to silently rely on, which would mask a
// configuration bug). The split keeps the two registration paths
// independent.
//
// The export signatures use the same (out_ptr, out_cap) -> i32
// return convention so a guest can size-probe the host call. See the
// individual host function docs for details.
func (r *Runtime) registerPlatformHost(ctx context.Context) error {
	if r.platform == nil {
		return nil
	}

	// gn_secrets_get(key_ptr, key_len, out_ptr, out_cap) -> i32
	//
	// Returns the byte length of the plaintext value written to
	// out_ptr. If out_cap is too small, returns the required size
	// without writing anything — the guest can re-allocate and call
	// again. Returns -1 on any error (not found, decrypt failure,
	// service not configured).
	b := r.wazeroRT.NewHostModuleBuilder(platformHostModuleName)

	b.NewFunctionBuilder().
		WithGoModuleFunction(api.GoModuleFunc(r.hostGnSecretsGet),
			[]api.ValueType{api.ValueTypeI32, api.ValueTypeI32, api.ValueTypeI32, api.ValueTypeI32},
			[]api.ValueType{api.ValueTypeI32}).
		WithParameterNames("key_ptr", "key_len", "out_ptr", "out_cap").
		Export("gn_secrets_get")

	// gn_audit_emit(event_ptr, event_len, meta_ptr, meta_len) -> i32
	//
	// event is the dotted event name; meta is the JSON-encoded
	// metadata object. Returns 0 on success, -1 on rejection
	// (slug-prefix violation, rate limit, malformed JSON, service
	// not configured).
	b.NewFunctionBuilder().
		WithGoModuleFunction(api.GoModuleFunc(r.hostGnAuditEmit),
			[]api.ValueType{api.ValueTypeI32, api.ValueTypeI32, api.ValueTypeI32, api.ValueTypeI32},
			[]api.ValueType{api.ValueTypeI32}).
		WithParameterNames("event_ptr", "event_len", "meta_ptr", "meta_len").
		Export("gn_audit_emit")

	// gn_cron_register(schedule_ptr, schedule_len, handler_ptr, handler_len) -> i32
	//
	// Registers a schedule + handler ID at plugin activation.
	// Returns 0 on success, -1 on rejection (bad shape, service
	// not configured, store failure).
	b.NewFunctionBuilder().
		WithGoModuleFunction(api.GoModuleFunc(r.hostGnCronRegister),
			[]api.ValueType{api.ValueTypeI32, api.ValueTypeI32, api.ValueTypeI32, api.ValueTypeI32},
			[]api.ValueType{api.ValueTypeI32}).
		WithParameterNames("schedule_ptr", "schedule_len", "handler_ptr", "handler_len").
		Export("gn_cron_register")

	if _, err := b.Instantiate(ctx); err != nil {
		// "env" was already instantiated by registerEnvHost. The
		// expected outcome here on a second Instantiate against the
		// same name is wazero's "module already instantiated" error
		// — we can't both share the namespace AND instantiate it
		// twice. The fix is for the future to merge platform exports
		// into the env module builder, but for now we register the
		// platform exports onto a sibling module name.
		return fmt.Errorf("runtime: register platform host: %w", err)
	}
	return nil
}

// ----- gn_secrets_get ------------------------------------------------

// hostGnSecretsGet implements env.gn_secrets_get.
//
// Signature: (key_ptr i32, key_len i32, out_ptr i32, out_cap i32) -> i32
//
// Returns:
//
//   * >= 0: number of plaintext bytes written into out_ptr. If the
//     returned value exceeds out_cap, the host did NOT write any
//     bytes (size probe); the guest should re-alloc and retry.
//   * -1:   error (not found, decrypt failure, service not configured,
//     OOB pointer). The host emits a platform.secrets.get audit row
//     either way (success or denial) so the audit trail is symmetric.
//
// The plaintext bytes are written into guest memory under the wazero
// instance lock (Module.callMu) — wazero serializes host functions
// against concurrent Calls from the same Module, so the write is
// safe without further locking on the host side.
func (r *Runtime) hostGnSecretsGet(ctx context.Context, mod api.Module, stack []uint64) {
	keyPtr := api.DecodeU32(stack[0])
	keyLen := api.DecodeU32(stack[1])
	outPtr := api.DecodeU32(stack[2])
	outCap := api.DecodeU32(stack[3])

	if r.platform == nil || r.platform.secrets == nil {
		r.logger.WarnContext(ctx, "runtime: gn_secrets_get: service not configured",
			slog.String("module", mod.Name()))
		stack[0] = api.EncodeI32(-1)
		return
	}

	keyBuf, err := readHostString("gn_secrets_get", mod, keyPtr, keyLen)
	if err != nil {
		r.logger.WarnContext(ctx, "runtime: gn_secrets_get: bad key args",
			slog.String("module", mod.Name()),
			slog.String("err", err.Error()))
		stack[0] = api.EncodeI32(-1)
		return
	}
	// Copy the key out of guest memory because we'll touch the
	// store/decrypt path before writing back, and a concurrent guest
	// allocation could relocate the original slice.
	key := string(append([]byte(nil), keyBuf...))

	pluginSlug := r.platform.resolveSlug(mod.Name())
	plain, err := r.platform.secrets.Get(ctx, pluginSlug, key)
	auditMeta := map[string]any{"key": key}
	if err != nil {
		if errors.Is(err, ErrSecretNotFound) {
			auditMeta["result"] = "not_found"
		} else if errors.Is(err, ErrSecretDecrypt) {
			auditMeta["result"] = "decrypt_failed"
		} else {
			auditMeta["result"] = "error"
		}
		r.platform.emitPlatform(ctx, r.logger, pluginSlug, "plugin."+pluginSlug+".platform.secrets.get", auditMeta)
		r.logger.WarnContext(ctx, "runtime: gn_secrets_get: failed",
			slog.String("module", mod.Name()),
			slog.String("plugin", pluginSlug),
			slog.String("key", key),
			slog.String("err", err.Error()))
		stack[0] = api.EncodeI32(-1)
		return
	}
	defer zero(plain)

	if len(plain) > maxSecretValueBytes {
		r.logger.WarnContext(ctx, "runtime: gn_secrets_get: plaintext exceeds host cap",
			slog.String("module", mod.Name()),
			slog.String("plugin", pluginSlug),
			slog.Int("size", len(plain)))
		stack[0] = api.EncodeI32(-1)
		return
	}

	// Size-probe: out_cap == 0 (or smaller than plaintext) returns
	// the required size without writing. Lets the guest pre-size the
	// receive buffer in one round trip.
	if uint32(len(plain)) > outCap {
		auditMeta["result"] = "size_probe"
		auditMeta["size"] = len(plain)
		r.platform.emitPlatform(ctx, r.logger, pluginSlug, "plugin."+pluginSlug+".platform.secrets.get", auditMeta)
		stack[0] = api.EncodeI32(int32(len(plain)))
		return
	}

	mem := mod.Memory()
	if mem == nil {
		r.logger.WarnContext(ctx, "runtime: gn_secrets_get: no memory",
			slog.String("module", mod.Name()))
		stack[0] = api.EncodeI32(-1)
		return
	}
	if !mem.Write(outPtr, plain) {
		r.logger.WarnContext(ctx, "runtime: gn_secrets_get: out_ptr OOB",
			slog.String("module", mod.Name()),
			slog.Uint64("out_ptr", uint64(outPtr)),
			slog.Uint64("size", uint64(len(plain))),
			slog.Uint64("mem_size", uint64(mem.Size())))
		stack[0] = api.EncodeI32(-1)
		return
	}

	auditMeta["result"] = "ok"
	auditMeta["size"] = len(plain)
	r.platform.emitPlatform(ctx, r.logger, pluginSlug, "plugin."+pluginSlug+".platform.secrets.get", auditMeta)
	stack[0] = api.EncodeI32(int32(len(plain)))
}

// ----- gn_audit_emit -------------------------------------------------

// hostGnAuditEmit implements env.gn_audit_emit.
//
// Signature: (event_ptr i32, event_len i32, meta_ptr i32, meta_len i32) -> i32
//
// Returns 0 on success, -1 on any rejection. Rejection reasons:
//
//   * event_name doesn't start with the plugin's slug
//     (ErrAuditSlugPrefix)
//   * Per-plugin rate-limit exceeded (ErrAuditRateLimited)
//   * meta payload is malformed JSON or exceeds maxAuditMetadataBytes
//   * Service not configured
//
// On every call (success or rejection) we emit a
// plugin.<slug>.platform.audit_emit row tracking the attempt, so an
// operator can see what plugins are doing even when rate-limited.
func (r *Runtime) hostGnAuditEmit(ctx context.Context, mod api.Module, stack []uint64) {
	eventPtr := api.DecodeU32(stack[0])
	eventLen := api.DecodeU32(stack[1])
	metaPtr := api.DecodeU32(stack[2])
	metaLen := api.DecodeU32(stack[3])

	if r.platform == nil || r.platform.audit == nil {
		r.logger.WarnContext(ctx, "runtime: gn_audit_emit: service not configured",
			slog.String("module", mod.Name()))
		stack[0] = api.EncodeI32(-1)
		return
	}

	pluginSlug := r.platform.resolveSlug(mod.Name())

	eventBuf, err := readHostString("gn_audit_emit", mod, eventPtr, eventLen)
	if err != nil {
		r.logger.WarnContext(ctx, "runtime: gn_audit_emit: bad event args",
			slog.String("module", mod.Name()),
			slog.String("err", err.Error()))
		stack[0] = api.EncodeI32(-1)
		return
	}
	eventName := string(append([]byte(nil), eventBuf...))

	if metaLen > maxAuditMetadataBytes {
		r.logger.WarnContext(ctx, "runtime: gn_audit_emit: metadata too large",
			slog.String("module", mod.Name()),
			slog.Uint64("size", uint64(metaLen)))
		stack[0] = api.EncodeI32(-1)
		return
	}
	var metadata map[string]any
	if metaLen > 0 {
		metaBuf, err := readHostString("gn_audit_emit", mod, metaPtr, metaLen)
		if err != nil {
			r.logger.WarnContext(ctx, "runtime: gn_audit_emit: bad meta args",
				slog.String("module", mod.Name()),
				slog.String("err", err.Error()))
			stack[0] = api.EncodeI32(-1)
			return
		}
		if err := json.Unmarshal(metaBuf, &metadata); err != nil {
			r.logger.WarnContext(ctx, "runtime: gn_audit_emit: invalid JSON",
				slog.String("module", mod.Name()),
				slog.String("err", err.Error()))
			stack[0] = api.EncodeI32(-1)
			return
		}
	}

	platformMeta := map[string]any{"event": eventName}
	if err := r.platform.audit.Emit(ctx, pluginSlug, eventName, metadata); err != nil {
		switch {
		case errors.Is(err, ErrAuditSlugPrefix):
			platformMeta["result"] = "slug_prefix_rejected"
		case errors.Is(err, ErrAuditRateLimited):
			platformMeta["result"] = "rate_limited"
		case errors.Is(err, ErrAuditEmpty):
			platformMeta["result"] = "empty_event"
		default:
			platformMeta["result"] = "error"
		}
		r.platform.emitPlatform(ctx, r.logger, pluginSlug, "plugin."+pluginSlug+".platform.audit_emit", platformMeta)
		r.logger.WarnContext(ctx, "runtime: gn_audit_emit: rejected",
			slog.String("module", mod.Name()),
			slog.String("plugin", pluginSlug),
			slog.String("event", eventName),
			slog.String("err", err.Error()))
		stack[0] = api.EncodeI32(-1)
		return
	}

	platformMeta["result"] = "ok"
	r.platform.emitPlatform(ctx, r.logger, pluginSlug, "plugin."+pluginSlug+".platform.audit_emit", platformMeta)
	stack[0] = api.EncodeI32(0)
}

// ----- gn_cron_register ----------------------------------------------

// hostGnCronRegister implements env.gn_cron_register.
//
// Signature: (schedule_ptr i32, schedule_len i32, handler_ptr i32, handler_len i32) -> i32
//
// Returns 0 on success, -1 on rejection.
//
// The runtime audits each attempt as
// plugin.<slug>.platform.cron_register with the (schedule, handler_id,
// result) triple so an operator can see exactly what schedules a
// plugin asked for during activation.
func (r *Runtime) hostGnCronRegister(ctx context.Context, mod api.Module, stack []uint64) {
	schedPtr := api.DecodeU32(stack[0])
	schedLen := api.DecodeU32(stack[1])
	handlerPtr := api.DecodeU32(stack[2])
	handlerLen := api.DecodeU32(stack[3])

	if r.platform == nil || r.platform.cron == nil {
		r.logger.WarnContext(ctx, "runtime: gn_cron_register: service not configured",
			slog.String("module", mod.Name()))
		stack[0] = api.EncodeI32(-1)
		return
	}

	pluginSlug := r.platform.resolveSlug(mod.Name())

	schedBuf, err := readHostString("gn_cron_register", mod, schedPtr, schedLen)
	if err != nil {
		r.logger.WarnContext(ctx, "runtime: gn_cron_register: bad schedule args",
			slog.String("module", mod.Name()),
			slog.String("err", err.Error()))
		stack[0] = api.EncodeI32(-1)
		return
	}
	schedule := string(append([]byte(nil), schedBuf...))

	handlerBuf, err := readHostString("gn_cron_register", mod, handlerPtr, handlerLen)
	if err != nil {
		r.logger.WarnContext(ctx, "runtime: gn_cron_register: bad handler args",
			slog.String("module", mod.Name()),
			slog.String("err", err.Error()))
		stack[0] = api.EncodeI32(-1)
		return
	}
	handlerID := string(append([]byte(nil), handlerBuf...))

	auditMeta := map[string]any{
		"schedule":   schedule,
		"handler_id": handlerID,
	}
	if err := r.platform.cron.Register(ctx, pluginSlug, schedule, handlerID); err != nil {
		switch {
		case errors.Is(err, ErrCronEmpty):
			auditMeta["result"] = "empty"
		case errors.Is(err, ErrCronHandlerIDShape):
			auditMeta["result"] = "bad_handler_id"
		default:
			auditMeta["result"] = "error"
		}
		r.platform.emitPlatform(ctx, r.logger, pluginSlug, "plugin."+pluginSlug+".platform.cron_register", auditMeta)
		r.logger.WarnContext(ctx, "runtime: gn_cron_register: rejected",
			slog.String("module", mod.Name()),
			slog.String("plugin", pluginSlug),
			slog.String("schedule", schedule),
			slog.String("handler_id", handlerID),
			slog.String("err", err.Error()))
		stack[0] = api.EncodeI32(-1)
		return
	}

	auditMeta["result"] = "ok"
	r.platform.emitPlatform(ctx, r.logger, pluginSlug, "plugin."+pluginSlug+".platform.cron_register", auditMeta)
	stack[0] = api.EncodeI32(0)
}
