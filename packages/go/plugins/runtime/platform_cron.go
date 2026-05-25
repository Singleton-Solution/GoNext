package runtime

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

// ErrCronEmpty is returned when a guest registers a schedule with an
// empty schedule expression or handler ID.
var ErrCronEmpty = errors.New("runtime: cron: schedule and handler_id are required")

// ErrCronHandlerIDShape is returned when a handler ID contains
// characters outside the allowed set [a-zA-Z0-9._-]. We constrain
// shape because the handler ID is used in the dispatched hook name
// and a permissive shape would let plugins fabricate hook names with
// dots and slashes that could collide with platform hook events.
var ErrCronHandlerIDShape = errors.New("runtime: cron: handler_id contains disallowed characters")

// CronStore is the persistence seam the runtime uses to record a
// plugin-registered schedule. Each call writes (or upserts via the
// (plugin_slug, handler_id) unique constraint) a row into
// plugin_cron_schedules. The leader-elected scheduler reads these
// rows at startup (and refreshes on activation events) to populate
// its in-memory registry.
//
// Register MUST be idempotent: a plugin that re-runs its activation
// hook (or that the host re-instantiates after a restart) calls
// Register with the same (slug, handler_id) and expects no error.
// Implementations should ON CONFLICT (plugin_slug, handler_id) DO
// UPDATE the schedule and re-enable the row.
type CronStore interface {
	Register(ctx context.Context, pluginSlug, schedule, handlerID string) error
}

// CronDispatcher is the seam between the leader-elected scheduler
// (when a registered schedule fires) and the hook bus. We declare
// this as an interface here so the runtime test doubles can avoid
// pulling in the real bus.
//
// Dispatch is called by the scheduler on the leader replica when a
// plugin's schedule fires. The implementation invokes the hook bus
// with hook name "plugin.cron.<pluginSlug>.<handlerID>". The plugin's
// activation hook is expected to have RegisterAction'd that exact
// name during boot.
type CronDispatcher interface {
	Dispatch(ctx context.Context, pluginSlug, handlerID string) error
}

// CronService bundles the store and dispatcher into the single
// dependency the host_platform.go ABI layer consumes. Construction
// in NewCronService is cheap; one CronService is wired at boot.
type CronService struct {
	store      CronStore
	dispatcher CronDispatcher

	// registered tracks the (slug, handler_id) pairs we've recorded
	// during this process lifetime. It's purely a cache to short-
	// circuit duplicate Register calls within a single activation —
	// the store is the source of truth.
	mu         sync.Mutex
	registered map[string]struct{}
}

// NewCronService bundles a store and dispatcher.
//
// dispatcher MAY be nil at construction — only Register is used by
// the WASM ABI, and the scheduler-side Fire calls the dispatcher
// separately. Code paths that only need Register (e.g. plugin
// activation) can pass a nil dispatcher and call Fire elsewhere.
func NewCronService(store CronStore, dispatcher CronDispatcher) *CronService {
	if store == nil {
		panic("runtime: NewCronService: store is required")
	}
	return &CronService{
		store:      store,
		dispatcher: dispatcher,
		registered: map[string]struct{}{},
	}
}

// Register persists a (pluginSlug, schedule, handlerID) tuple. The
// schedule expression is NOT parsed here — the cron scheduler validates
// expressions when it pulls the row into its in-memory registry, so a
// bad expression surfaces at scheduler-load time rather than at the
// hot plugin-activation path.
//
// handlerID is constrained to [a-zA-Z0-9._-] so it can safely become
// part of a hook name later. Empty values are rejected before the
// shape check so the error from a bare empty string is the more
// informative ErrCronEmpty.
func (s *CronService) Register(ctx context.Context, pluginSlug, schedule, handlerID string) error {
	if pluginSlug == "" {
		return errors.New("runtime: cron: pluginSlug is required")
	}
	if schedule == "" || handlerID == "" {
		return ErrCronEmpty
	}
	if !isHandlerIDShape(handlerID) {
		return fmt.Errorf("%w: %q", ErrCronHandlerIDShape, handlerID)
	}

	// In-process dedupe: cheap short-circuit for an activation hook
	// that re-runs Register inside the same process. The store-side
	// idempotency still kicks in on a restart.
	cacheKey := pluginSlug + "|" + handlerID + "|" + schedule
	s.mu.Lock()
	if _, ok := s.registered[cacheKey]; ok {
		s.mu.Unlock()
		return nil
	}
	s.mu.Unlock()

	if err := s.store.Register(ctx, pluginSlug, schedule, handlerID); err != nil {
		return fmt.Errorf("runtime: cron: store register: %w", err)
	}

	s.mu.Lock()
	s.registered[cacheKey] = struct{}{}
	s.mu.Unlock()
	return nil
}

// Fire is the scheduler-side entry. The leader-elected scheduler in
// packages/go/jobs/cron calls this when a plugin schedule's next-fire
// time elapses; we delegate to the configured CronDispatcher (which
// in production wraps a hook bus Do call) so the plugin's WASM
// handler runs through the bus's panic-recovery + metrics envelope.
//
// Returning the dispatcher error verbatim lets the scheduler decide
// what to log; the scheduler's existing fire() function already
// downgrades a handler error to a warning so a single bad plugin
// can't knock the loop out.
func (s *CronService) Fire(ctx context.Context, pluginSlug, handlerID string) error {
	if s.dispatcher == nil {
		return errors.New("runtime: cron: no dispatcher configured")
	}
	if pluginSlug == "" || handlerID == "" {
		return errors.New("runtime: cron: Fire requires non-empty slug and handler")
	}
	return s.dispatcher.Dispatch(ctx, pluginSlug, handlerID)
}

// HookBusDispatcher is a CronDispatcher backed by the hook bus. It
// fires the action "plugin.cron.<slug>.<handlerID>" — the plugin's
// activation code is expected to RegisterAction that exact name.
//
// We declare a minimal HookFirer interface here rather than depending
// on the concrete hooks.Bus type so this package doesn't pull in
// packages/go/hooks as a hard dependency (kept consistent with the
// rest of runtime which avoids cross-package coupling for testability).
type HookBusDispatcher struct {
	bus HookFirer
}

// HookFirer is the subset of hooks.Bus.Do the dispatcher consumes.
// hooks.Bus satisfies this; tests inject their own fake.
type HookFirer interface {
	Do(ctx context.Context, name string, args ...any) error
}

// NewHookBusDispatcher wraps bus. bus MUST be non-nil — a nil bus
// would NPE on Dispatch.
func NewHookBusDispatcher(bus HookFirer) *HookBusDispatcher {
	if bus == nil {
		panic("runtime: NewHookBusDispatcher: bus is required")
	}
	return &HookBusDispatcher{bus: bus}
}

// Dispatch fires the hook bus action for this plugin/handler pair.
// The hook name shape is "plugin.cron.<slug>.<handlerID>" — fixed so
// the plugin author knows what to RegisterAction against.
//
// We pass the slug and handlerID as args so a handler that hooks
// multiple cron entries can distinguish them at runtime without
// parsing the hook name.
func (d *HookBusDispatcher) Dispatch(ctx context.Context, pluginSlug, handlerID string) error {
	if pluginSlug == "" || handlerID == "" {
		return errors.New("runtime: cron dispatch: empty slug or handler")
	}
	hook := cronHookName(pluginSlug, handlerID)
	return d.bus.Do(ctx, hook, pluginSlug, handlerID)
}

// cronHookName is the canonical hook name for a plugin cron firing.
// Exported as a helper so the plugin activation code (in a sibling
// package) doesn't have to hand-roll the same string.
func cronHookName(pluginSlug, handlerID string) string {
	return "plugin.cron." + pluginSlug + "." + handlerID
}

// CronHookName re-exports cronHookName so callers outside this
// package can ask "what hook name will my schedule fire under?"
// without parsing the format.
func CronHookName(pluginSlug, handlerID string) string {
	return cronHookName(pluginSlug, handlerID)
}

// isHandlerIDShape reports whether s is composed only of characters
// allowed in a handler ID: ASCII letters, digits, dot, underscore,
// hyphen. The set is deliberately conservative — anything outside it
// could collide with hook-bus naming conventions or with shell-style
// metacharacters that some downstream consumer might glob.
//
// Empty s returns false (callers check empty separately for the
// more informative ErrCronEmpty).
func isHandlerIDShape(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z':
		case c >= 'A' && c <= 'Z':
		case c >= '0' && c <= '9':
		case c == '.' || c == '_' || c == '-':
		default:
			return false
		}
	}
	return true
}

// Verify s starts/ends with allowed bytes — defensive; the loop
// already covers this but a separate guard would help future
// changes. Stub kept here as a no-op so the lint isn't tempted to
// inline the loop further.
var _ = strings.HasPrefix
