package runtime

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// ErrAuditSlugPrefix is returned by AuditSink.Emit when the event name
// does not start with the plugin's slug after the platform "plugin."
// prefix. Plugins must namespace their events with their own slug so
// the audit log search ("show me events from plugin foo") is exact
// rather than fuzzy.
var ErrAuditSlugPrefix = errors.New("runtime: audit event must start with plugin slug")

// ErrAuditEmpty is returned by AuditSink.Emit when the event name is
// empty after the slug-prefix check. Empty events would still write
// (the audit row's CHECK only requires length > 0 after the platform
// prefix), but they're useless and almost always a guest bug.
var ErrAuditEmpty = errors.New("runtime: audit event name is empty")

// ErrAuditRateLimited is returned by AuditSink.Emit when the plugin
// has exceeded its per-plugin emission rate. We reject rather than
// silently drop so the plugin author sees the trap and can fix the
// emit-in-tight-loop bug — silent drops would let a misbehaving
// plugin chew through the audit table without any feedback.
var ErrAuditRateLimited = errors.New("runtime: audit rate limit exceeded")

// AuditEmitterFunc is the minimal sink shape the runtime needs.
// audit.Emitter satisfies this — we declare an interface here so
// runtime tests don't have to pull in audit.PostgresStore.
type AuditEmitterFunc interface {
	// Emit records one audit event. The pluginSlug is set by the
	// runtime caller (so plugins can't forge identity); eventType is
	// the rate-limited, slug-stripped name; metadata is whatever the
	// guest passed in (already JSON-decoded).
	Emit(ctx context.Context, pluginSlug, eventType string, metadata map[string]any) error
}

// DefaultAuditRatePerMinute is the per-plugin emission cap used when
// AuditSinkConfig.PerPluginPerMinute is zero. 100/min ≈ 1.67/s
// sustained — enough for legitimate event chains (publish + index +
// notify per save) and small enough that a runaway loop trips the
// limit before noticing.
const DefaultAuditRatePerMinute = 100

// AuditSinkConfig tunes the AuditSink.
//
// PerPluginPerMinute is the steady-state allowance in events per
// minute, applied as a token bucket with a one-minute window. Zero
// means DefaultAuditRatePerMinute.
//
// Burst is the bucket capacity — how many events a quiet plugin can
// fire back-to-back before the per-minute drip rate becomes binding.
// Zero means PerPluginPerMinute (i.e., a one-second-equivalent burst,
// the conservative default). Set to a larger value if your workload
// has legitimate spikes that exceed the steady-state rate.
//
// NowFunc replaces time.Now for tests so a rate-limit test doesn't
// have to sleep through a real minute.
type AuditSinkConfig struct {
	PerPluginPerMinute int
	Burst              int
	NowFunc            func() time.Time
}

// AuditSink is the per-plugin audit emitter exposed to WASM through
// gn_audit_emit. It wraps an underlying audit.Emitter with two host-
// side policies:
//
//  1. Slug-prefix enforcement: the event name MUST start with the
//     plugin's slug (after the platform "plugin." prefix the host
//     adds). Plugins emitting events for other plugins would defeat
//     the whole point of the actor_label column in the audit log.
//
//  2. Per-plugin rate limit: a token bucket caps the per-minute
//     emission rate (default 100/min). Rejected calls return
//     ErrAuditRateLimited rather than silently dropping.
//
// Plugins see exactly one trap reason on rejection — the audit row is
// never written when the slug check fails or the bucket is empty.
//
// AuditSink is goroutine-safe; the bucket map is guarded by a mutex.
type AuditSink struct {
	emitter AuditEmitterFunc
	cfg     AuditSinkConfig

	mu      sync.Mutex
	buckets map[string]*tokenBucket
}

// NewAuditSink wraps emitter with the slug-prefix gate and the rate
// limiter. emitter is required; defaults fill in the rest.
func NewAuditSink(emitter AuditEmitterFunc, cfg AuditSinkConfig) *AuditSink {
	if emitter == nil {
		panic("runtime: NewAuditSink: emitter is required")
	}
	if cfg.PerPluginPerMinute <= 0 {
		cfg.PerPluginPerMinute = DefaultAuditRatePerMinute
	}
	if cfg.Burst <= 0 {
		cfg.Burst = cfg.PerPluginPerMinute
	}
	if cfg.NowFunc == nil {
		cfg.NowFunc = time.Now
	}
	return &AuditSink{
		emitter: emitter,
		cfg:     cfg,
		buckets: map[string]*tokenBucket{},
	}
}

// Emit records a single audit event from the plugin identified by
// pluginSlug. eventName is the guest-supplied name; metadata is the
// guest-supplied JSON-decoded map.
//
// The slug-prefix rule:
//
//   * Plugins emit events under their own slug. The expected guest-
//     side name is "<slug>.<noun>.<verb>" (e.g. "seo.sitemap.regen").
//   * The host transforms this to "plugin.<slug>.<noun>.<verb>" before
//     handing it to the audit store — the "plugin." prefix is the
//     contract documented in docs/06-auth-permissions.md §14.6.
//   * A plugin attempting to emit "other-plugin.foo.bar" is rejected
//     with ErrAuditSlugPrefix. Emission of a bare event like
//     "foo.bar" without the slug prefix is also rejected — guests
//     have no namespace to emit under except their own.
//
// Severity is hardcoded to info in the underlying call: the runtime
// caps plugin-emitted severity at info per the issue #183 rules so a
// plugin can't elevate noise to the page-the-operator tier. Operators
// raising specific plugin events to warning/critical do so via host-
// side alerting rules, not via the plugin ABI.
func (s *AuditSink) Emit(ctx context.Context, pluginSlug, eventName string, metadata map[string]any) error {
	if pluginSlug == "" {
		// The runtime fills this from the trusted module identity, so
		// an empty slug means the runtime forgot to thread context.
		// Surface as a host bug rather than a guest bug.
		return errors.New("runtime: audit emit: pluginSlug is required")
	}
	if eventName == "" {
		return ErrAuditEmpty
	}

	// Strip a redundant "plugin." prefix the guest may have included
	// (some plugin authors mirror the host convention out of caution).
	// We re-add it below so the on-disk shape is uniform.
	stripped := strings.TrimPrefix(eventName, "plugin.")
	// Enforce that the (possibly stripped) name begins with the slug.
	// Allowed shapes:
	//
	//   <slug>            — bare event (rare; usually a typo, but legal)
	//   <slug>.<rest>     — the canonical case
	//
	// "<slug>foo.bar" is REJECTED because foo could be a different
	// plugin's identity. The exact match boundary is "end-of-string"
	// OR "followed by a dot".
	if stripped != pluginSlug && !strings.HasPrefix(stripped, pluginSlug+".") {
		return fmt.Errorf("%w: %q (slug=%q)", ErrAuditSlugPrefix, eventName, pluginSlug)
	}

	// Rate-limit before incurring the store I/O. Rejected calls do not
	// consume a token (the bucket is reservation-based — Take only
	// withdraws if the token is available).
	if !s.takeToken(pluginSlug) {
		return ErrAuditRateLimited
	}

	final := "plugin." + stripped
	if err := s.emitter.Emit(ctx, pluginSlug, final, metadata); err != nil {
		// Return the raw error so the runtime can decide whether to
		// trap or log-and-continue. The token has already been
		// withdrawn — we deliberately do NOT refund on emitter
		// failure, because a flapping store would otherwise let a
		// runaway plugin bypass the limiter while still spending
		// store cycles.
		return fmt.Errorf("runtime: audit emit: %w", err)
	}
	return nil
}

// takeToken pulls one token from the named plugin's bucket. Returns
// true if the token was taken (the call is allowed) or false if the
// bucket was empty.
//
// The bucket is created lazily on first use — most plugins never emit
// audit events, so pre-creating one per plugin would waste memory.
func (s *AuditSink) takeToken(pluginSlug string) bool {
	s.mu.Lock()
	b, ok := s.buckets[pluginSlug]
	if !ok {
		b = newTokenBucket(s.cfg.PerPluginPerMinute, s.cfg.Burst, s.cfg.NowFunc)
		s.buckets[pluginSlug] = b
	}
	s.mu.Unlock()
	// Bucket math runs outside the map lock to avoid holding it across
	// the now() call (which can be a test-injected expensive function).
	return b.take()
}

// tokenBucket is a minimal token bucket with steady-state refill in
// events-per-minute. Not a separate file because the only consumer is
// the AuditSink — keeping it private avoids growing the runtime
// package's exported surface.
//
// State:
//
//   * tokens — the current bucket fill (floating-point so partial
//     refill between calls accumulates correctly).
//   * cap    — the bucket capacity (the burst limit).
//   * rate   — tokens added per second (PerPluginPerMinute / 60).
//   * last   — the moment we last refilled. Each take() advances this.
//
// The mutex serializes take() — concurrent emits from the same plugin
// (different goroutines) are uncontended because of the per-plugin
// map keying, but multiple Emits from the same plugin's wasm calls
// can interleave on goroutines if the host invokes them concurrently.
type tokenBucket struct {
	mu     sync.Mutex
	tokens float64
	cap    float64
	rate   float64 // tokens per second
	last   time.Time
	now    func() time.Time
}

// newTokenBucket constructs a bucket with the given per-minute rate
// and burst capacity. The bucket starts full (so a fresh plugin can
// emit up to `burst` events without waiting for refill).
func newTokenBucket(perMinute, burst int, now func() time.Time) *tokenBucket {
	if now == nil {
		now = time.Now
	}
	return &tokenBucket{
		tokens: float64(burst),
		cap:    float64(burst),
		rate:   float64(perMinute) / 60.0,
		last:   now(),
		now:    now,
	}
}

// take attempts to withdraw one token. Returns true on success; false
// if the bucket is empty (no refund needed because nothing was taken).
//
// Refill happens lazily on each call: we add (elapsed * rate) tokens,
// clamped at cap, before checking the >= 1 threshold. Floating-point
// is fine here because the values are small (cap << 2^53) and
// rounding errors at this scale don't change semantics over realistic
// time windows.
func (b *tokenBucket) take() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := b.now()
	elapsed := now.Sub(b.last).Seconds()
	if elapsed > 0 {
		b.tokens += elapsed * b.rate
		if b.tokens > b.cap {
			b.tokens = b.cap
		}
		b.last = now
	}
	if b.tokens >= 1 {
		b.tokens -= 1
		return true
	}
	return false
}
