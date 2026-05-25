# GoNext Open-Issue Triage Report

Generated: 2026-05-25. 159 open issues classified against current main.

| Issue | Status | Area | Title (truncated) | Evidence |
|------|--------|------|-------------------|----------|
| 4    | DONE    | migration,db | Integrate golang-migrate with migrations/ directory and CLI | migrations/000001..000028 + cli/gonext/cmd/migrate/ |
| 12   | DONE    | admin | Admin app: scaffold Next.js 14 SPA separate from public web | apps/admin/ Next.js app with (authenticated) + (public) groups |
| 14   | DONE    | devops | Dockerfile and docker-compose for API + Postgres + Redis | docker-compose.yml, docker-compose.dev.yml, docker-compose.override.yml, .dockerignore |
| 17   | DONE    | devops | GitHub Actions CI: lint, build, test, migrate up/down | .github/workflows/ci.yml with golangci-lint, go test, pnpm test, OpenAPI validate |
| 26   | DONE    | media,db | Media schema: tables, indexes, triggers | migrations/000024_media.up.sql |
| 38   | DONE    | admin,media | Media library admin | apps/admin/src/app/(authenticated)/media/ + [id] detail |
| 42   | DONE    | admin | Comments moderation admin | apps/admin/src/app/(authenticated)/comments/ + apps/api/internal/admin/comments/ |
| 56   | DONE    | admin,auth | Roles & capabilities matrix view | apps/admin/src/app/(authenticated)/users/ + packages/go/policy/capabilities.go |
| 57   | DONE    | devops | Add Docker Compose stack for dev / small self-host | docker-compose.dev.yml + docker-compose.yml |
| 58   | DONE    | admin,theme-system | Site Editor admin page (FSE) | apps/admin/src/app/(authenticated)/appearance/site-editor/SiteEditorClient.tsx |
| 61   | DONE    | admin | Plugins admin (install, activate, capability review) | apps/admin/src/app/(authenticated)/plugins/ with install + CapabilityReview |
| 67   | DONE    | api,web,admin | CSP nonce delivery Go → Next.js (X-Script-Nonce) | packages/go/middleware/security/nonce.go + apps/admin/middleware.ts |
| 68   | DONE    | web,theme-system | CSS custom properties emitter from theme.json | packages/ts/theme-sdk/src/theme-json.ts |
| 72   | DONE    | devops | Add HPA on core-api (CPU + memory targets) | deploy/helm/gonext/templates/api-hpa.yaml |
| 73   | DONE    | plugin-host | Hook bus: abstract Bus interface + in-process dispatcher | packages/go/hooks/bus.go + hooks.go + order.go |
| 81   | DONE    | worker,devops | Add KEDA-driven HPA on core-worker (Asynq queue depth) | deploy/helm/gonext/templates/worker-hpa.yaml (KEDA ScaledObject) |
| 82   | DONE    | api,security | Bluemonday sanitization profiles for block content | apps/api/internal/rest/comments/sanitize.go uses bluemonday |
| 84   | DONE    | api,db | Slug-change redirects: write to redirects table + 301 middleware | packages/go/redirects/store.go + middleware.go + migrations/000027 |
| 85   | DONE    | plugin-host | Host ABI: raw imports, MessagePack codec, status codes, host_set_result/host_alloc | packages/go/plugins/abi/hooks/abi.go + marshal.go |
| 88   | DONE    | worker,jobs | Implement cron leader election via Redis lease | packages/go/jobs/cron/lease.go + scheduler.go |
| 93   | DONE    | block-editor | Block inserter (slash + button + sidebar) | packages/ts/blocks-editor/src/block-inserter.tsx |
| 98   | DONE    | cli | gonext CLI scaffold (cobra, talks to server) | cli/gonext/main.go + cli/gonext/cmd/{init,bench,config,plugin,migrate,theme,revisions} |
| 101  | DONE    | db,cache | cache_invalidations outbox table | migrations/000013_outbox.up.sql |
| 102  | DONE    | api,devops | Add /healthz and /readyz endpoints with dependency checks | apps/api/internal/healthz/ |
| 103  | DONE    | block-editor | Block inspector sidebar (Block + Document tabs) | packages/ts/blocks-editor/src/editor-chrome.tsx InspectorTabs |
| 104  | DONE    | api,worker | Webhook delivery (subscription, signed, retried) | packages/go/webhooks/delivery/ + apps/api/internal/admin/webhooks/ + migrations/000025 |
| 110  | DONE    | api,db | Database connection pooling (pgxpool config) | packages/go/db/pool.go |
| 113  | DONE    | api | Repository interface and pgx-backed implementation | apps/api/internal/graphql/resolvers/repo.go + packages/go/db/pool.go |
| 116  | DONE    | api,auth | User signup flow | apps/api/internal/setup/handler.go + auth/login + admin/users/new |
| 121  | DONE    | api,security | Boot-time required-secrets validation | packages/go/secrets/require.go |
| 123  | DONE    | api,block-editor | Autosave persistence flow | apps/api/internal/rest/posts/autosave.go + packages/ts/blocks-editor/src/autosave/useAutosave.ts |
| 137  | DONE    | api | Slug generation: ASCII-fold, hyphenate, collision suffix | apps/api/internal/rest/posts/validate.go validateSlug |
| 168  | DONE    | api,security | GraphQL query cost analyzer with per-role budgets | apps/api/internal/graphql/cost/cost.go |
| 160  | DONE    | block-editor | Core block: Columns + Column | packages/ts/blocks-core/src/columns/ |
| 171  | DONE    | block-editor | Core block: Gallery | packages/ts/blocks-core/src/gallery/ |
| 173  | DONE    | block-editor | Core block: Code | packages/ts/blocks-core/src/code/ |
| 176  | DONE    | api,web,security | Public-form CSRF tokens (HMAC + anon-cookie binding) | packages/go/middleware/csrf/csrf.go |
| 177  | DONE    | api,auth | API tokens (PAT) + scopes | packages/go/auth/pat/ + migrations/000026 + apps/admin/.../settings/tokens/ |
| 179  | DONE    | block-editor,migration | Gutenberg block parser + WP-to-gonext mapping | packages/go/migrate/html2blocks/gutenberg.go |
| 180  | DONE    | block-editor | Core block: Spacer | packages/ts/blocks-core/src/spacer/ |
| 182  | DONE    | block-editor | Core block: Separator | packages/ts/blocks-core/src/separator/ |
| 185  | DONE    | api,security | Unified rate-limit middleware (pkg/security/ratelimit) | packages/go/ratelimit/middleware.go + limiter.go |
| 189  | DONE    | block-editor | Block patterns library | packages/ts/blocks-patterns/src/patterns/ (20+ patterns) |
| 209  | DONE    | api,web,observability | RUM beacon endpoint + Next.js web-vitals integration | apps/api/internal/admin/rum/beacon.go + packages/ts/rum-beacon/ |
| 212  | DONE    | migration,db | Permalink redirects table seeding from migration | migrations/000027_redirects.up.sql + packages/go/redirects/ |
| 221  | DONE    | admin,observability | Build admin System Status page | apps/admin/src/app/(authenticated)/status/StatusPage.tsx + apps/api/internal/admin/status/ |
| 236  | DONE    | admin | Admin: Reading settings page | apps/admin/src/app/(authenticated)/settings/reading/ReadingForm.tsx |
| 21   | PARTIAL | plugin-host | Plugin host: circuit breaker with auto-deactivation | lifecycle/ has Activate/Deactivate states but no breaker / trip counter / auto-deactivate |
| 22   | PARTIAL | admin,theme-system | Customizer (live preview iframe + postMessage) | customizer/components/PreviewFrame.tsx uses iframe + URL param overrides — comments explicitly say no postMessage |
| 27   | PARTIAL | plugin-host | Plugin bundle: .gnplugin parser, size caps, hash, ZIP-slip-safe extraction | cli/gonext/internal/plugintest/bundle.go parses .gnplugin; no explicit zip-slip / size-cap guards found in plugin host runtime |
| 30   | PARTIAL | media | Image variant generation via libvips/govips | packages/go/media/imageproc/imageproc.go uses Go's image/jpeg+nativewebp; comment says "libvips defaults" but no govips dependency |
| 35   | PARTIAL | admin | Post edit screen (hosts block editor) | apps/admin/.../posts/page.tsx is list-only; no [id] detail page hosting BlockEditCanvas |
| 47   | PARTIAL | web,media | Responsive image helper (<picture> + srcset) | packages/go/media/imageproc/srcset.go builds srcset; no React component / web/src renderer |
| 53   | PARTIAL | plugin-host | Plugin migrations: per-plugin SQL runner with namespace-enforcing static linter | manager.go has Install up-migrations support; no static linter for namespace enforcement |
| 78   | PARTIAL | api | REST API: comments, media, users, terms | rest/comments + admin/media + WPREST users/categories/tags exist; no native /api/v1 endpoints for media/users/terms |
| 80   | PARTIAL | api,cache | HTTP cache headers (Cache-Control, ETag, Vary) | auth middleware sets Cache-Control no-store; no general ETag/Vary middleware |
| 86   | PARTIAL | api,web,cache | ISR revalidation webhook contract (Go to Next.js) | apps/web is ISR-friendly (route.ts with revalidate); no Go-side webhook contract emitting on publish |
| 91   | PARTIAL | api,cache | Redis fragment cache with tag-based invalidation | packages/go/redis/client.go exists; no fragment-cache implementation / tag invalidation worker |
| 100  | PARTIAL | block-editor | Block toolbar (floating, composable) | block-transform-toolbar.tsx is transform-only; no general floating composable toolbar |
| 117  | PARTIAL | block-editor | Multi-select + drag-drop reorder (dnd-kit) | block-edit-canvas exists; no @dnd-kit dependency or multi-select state |
| 127  | PARTIAL | admin,block-editor | Revisions browse + restore | packages/go/revisions/ store + pruner exist; no admin UI for browse/restore |
| 152  | PARTIAL | api,jobs | Comment moderation: pre_comment filter, anti-abuse, IP redaction | admin/comments + rest/comments/submit.go + sanitize.go exist; no pre_comment hook, anti-abuse, IP redaction |
| 159  | PARTIAL | api,auth,security | Passkeys (WebAuthn) | totp + password + oauth in packages/go/auth/; no webauthn package or routes |
| 172  | PARTIAL | jobs,observability | Add Asynq queue metrics (depth, active, lag, retries, DLQ) | jobs/asynq/metrics.go has processed/failed/inflight; no queue depth/lag/retries/DLQ |
| 186  | PARTIAL | observability | Wire OTel tracing with W3C propagation and OTLP export | go.mod has otelhttp dep; audit/middleware.go uses otel; no full TracerProvider wire-up in apps/api main.go |
| 200  | PARTIAL | plugin-host,observability | Host ABI: log, i18n, clock + structured trap event emission | runtime/host.go exports gn_log + gn_time_ms + gn_panic; no i18n or structured trap-event surface |
| 235  | PARTIAL | admin | Dashboard widget: Quick draft | apps/admin/src/app/(authenticated)/page.tsx has Quick draft placeholder card — no input form / persist |
| 13   | MISSING | admin,theme-system | Theme installer (zip upload, manifest validation) | No theme-zip upload route in apps/api; no admin theme install page |
| 18   | MISSING | admin,theme-system | Theme switcher UI in admin | No themes/ directory under apps/admin/src/app; only customizer + site-editor |
| 20   | MISSING | api,media | Direct-to-S3 presigned upload flow | No presigned-upload endpoint in apps/api/internal/admin/media or packages/go/media |
| 23   | MISSING | api,media | S3 multipart upload for large files | No S3 driver / multipart handler in apps/api or packages/go/media |
| 37   | MISSING | api,media | Image proxy /img/{id}/{spec} with on-the-fly transforms | No /img route registered in apps/api/cmd/server/main.go |
| 46   | MISSING | theme-system | Child theme override resolution | No childTheme / parentTheme resolution in packages/go/theme |
| 52   | MISSING | worker,media,jobs | Video transcoding (HLS via ffmpeg + Asynq) | No ffmpeg / hls / transcoding task in apps/worker or packages/go/media |
| 54   | MISSING | admin,theme-system | Menus data model + admin builder + rendering | No menus table in migrations; no menu admin in apps/admin |
| 59   | MISSING | api,admin,security | Author strict admin CSP with Trusted Types | csp/preset.go + trusted_types.go exist as primitives; no admin strict-CSP preset applied |
| 60   | MISSING | worker,media,jobs | Document thumbnails + text extraction (PDF first) | No PDF thumbnail / text-extraction code in packages/go or apps/worker |
| 63   | MISSING | plugin-host | Plugin updates: versioned install + atomic swap + drain + rollback retention | lifecycle/manager.go has Install/Activate/Deactivate; no versioned update + atomic swap surface |
| 64   | MISSING | media | Storage driver interface (S3, R2, GCS, Azure, fs) | packages/go/media is only coalescer + imageproc; no storage driver interface |
| 65   | MISSING | admin | Themes admin | No themes/ subdirectory under apps/admin/src/app/(authenticated)/appearance — only customizer + site-editor |
| 69   | MISSING | admin,media | Media collections (folders) with ltree paths | No media_collections table; media admin has no folder UI |
| 71   | MISSING | api,worker,media | Bulk media operations (delete/move/tag/AI-alt) | apps/admin/.../media has no bulk UI; no bulk endpoint in admin/media handler |
| 90   | MISSING | admin,security | DOMPurify + Trusted Types in admin/editor | plugin-frontend-host/trusted-types.ts exists for plugins; no DOMPurify use in admin/editor |
| 94   | MISSING | worker,jobs,cache | Tag-based cache invalidation worker | No cache invalidation worker task registered in apps/worker |
| 97   | MISSING | api,web,security | SVG, MathML, and iframe sanitization rules | Only HTML bluemonday for comments; no SVG/MathML/iframe-specific sanitizer |
| 108  | MISSING | block-editor,cache | Block render cache (per-block, version-keyed) | No block-render cache code in packages/go or apps/api |
| 111  | MISSING | block-editor | Document outline + list view | blocks-editor has inserter + canvas + inspector tabs; no DocumentOutline / ListView component |
| 114  | MISSING | api,plugin-host,security | Per-plugin secret encryption at rest (AES-256-GCM) | packages/go/secrets/ exists with env/file/noop stores; no AES-256-GCM encryption layer |
| 115  | MISSING | api,db | DataLoader batching for GraphQL + query budgets in CI | dataloader/loader.go exists; no CI step enforcing query budgets |
| 118  | MISSING | plugin-host | Host ABI: db.read / db.write via per-plugin Postgres role + scoped views | No db.read/db.write surfaces in plugins/abi or runtime/host.go gn_ exports |
| 125  | MISSING | plugin-host | Host ABI: http.fetch with allowlist + private-IP block + rate limit + redirect cap | No http.fetch host export in runtime/host.go |
| 130  | MISSING | plugin-host,devops,security | Plugin signing pipeline (cosign / Sigstore) | No cosign/sigstore in .github/workflows or packages/go/plugins |
| 134  | MISSING | api,block-editor | Server-side block render walker (Go) | No render walker / Block render in packages/go; only TS CORE_SERVER_RENDERERS |
| 136  | MISSING | plugin-host | Host ABI: http.serve — plugin REST routes mounted at /api/plugins/{slug}/... | No /api/plugins/{slug} mount in apps/api/cmd/server/main.go |
| 138  | MISSING | devops | Document multi-region seams (config flags, fan-out URLs) for v2 readiness | No multi-region docs found in docs/ |
| 139  | MISSING | web,devops,security | Theme signing pipeline (cosign) | No cosign in .github/workflows for themes |
| 140  | MISSING | api,auth,security | Password reset flow | No /auth/password-reset route in apps/api/cmd/server/main.go; no handler under apps/api/internal/auth |
| 142  | MISSING | devops,security | SBOM generation (CycloneDX via syft) for every release | No SBOM workflow in .github/workflows |
| 143  | MISSING | api,jobs | Content state machine + scheduled publisher + GC jobs | cron/seed.go only seeds revisions.purge; no scheduled-publisher task |
| 146  | MISSING | plugin-host | Host ABI: kv (Redis), queue (Asynq), email (host mailer) with namespacing + quotas | No kv/queue/email host exports in runtime/host.go |
| 149  | MISSING | block-editor | Core block: Query (dynamic loop) | No query/ subdir under packages/ts/blocks-core/src |
| 151  | MISSING | api,security | Hardened HTTP client with SSRF guard (pkg/safehttp) | No packages/go/safehttp; only httpx with RequestID middleware |
| 154  | MISSING | block-editor | Core block: Navigation (dynamic, mobile aware) | No navigation/ subdir under packages/ts/blocks-core/src |
| 155  | MISSING | plugin-host | Host ABI: media.read/write (signed URLs) + users.read (field allowlist) | No media.read/users.read host exports in runtime/host.go |
| 161  | MISSING | api,security | Input validation strict mode (OpenAPI + GraphQL) | No strict-mode middleware enforcing OpenAPI request validation |
| 162  | MISSING | api,plugin-sdk | Custom fields: JSON Schema field groups + MetaStore API | jsonschemautil exists; no MetaStore / field-group API |
| 163  | MISSING | migration | WP REST API source (live WP, no DB access) | migrate/ has WXR importer only; no live-WP REST source |
| 164  | MISSING | block-editor | Core block: Media & Text | No media-text/ subdir under packages/ts/blocks-core/src |
| 165  | MISSING | observability,db | Add database metrics (pgx query duration, pool, replication lag) | No pgx-metrics middleware in packages/go/db or middleware/metrics |
| 166  | MISSING | plugin-host | Host ABI: secrets store with per-plugin DEK + implicit cap + audit-logged reads | No secrets ABI in plugins/abi or runtime/host.go |
| 174  | MISSING | migration | Shortcode handling (map / preserve / strip) | No shortcode parsing in packages/go/migrate |
| 175  | MISSING | plugin-host,cache | Host ABI: cache.invalidate(tags) writing into cache_invalidations outbox | No cache_invalidations table (only outbox); no host ABI |
| 181  | MISSING | plugin-host,observability | Add WASM plugin metrics (fuel, timeout, ABI, instance lifecycle) | runtime/limits/ exists; no Prometheus metrics for fuel/timeout/ABI/lifecycle |
| 183  | MISSING | plugin-host | Host ABI: audit.emit(event, meta) with slug-prefix enforcement and rate limit | No audit.emit host export in runtime/host.go |
| 187  | MISSING | media,migration | Media migration (copy mode + proxy mode) | No media migration in packages/go/migrate/importer/ |
| 190  | MISSING | devops,security | govulncheck + osv-scanner + semgrep in CI | .github/workflows/ci.yml has none of these tools |
| 191  | MISSING | plugin-host,jobs | Host ABI: cron with leader-elected scheduler firing through the hook bus | cron lease/scheduler exist; no plugin-cron host ABI |
| 192  | MISSING | migration | URL rewriting in migrated content | No URL-rewrite pass in packages/go/migrate/importer |
| 193  | MISSING | admin,block-editor | Reusable / synced blocks (core/block) | blocks-sdk/types.ts has `reusable?` flag only; no core/block implementation, no DB table |
| 194  | MISSING | plugin-host,observability | Wrap WASM plugin hooks in OTel spans + expose span ABI to plugins | No OTel span wrapping in plugins/runtime or abi/hooks |
| 196  | MISSING | devops,security | Add gosec and gitleaks to CI | .github/workflows/ci.yml has neither |
| 197  | MISSING | auth,migration,security | User + phpass password migration | No phpass implementation in packages/go/auth/password |
| 198  | MISSING | block-editor | Block deprecation + migration pipeline | blocks-sdk/migrate.ts exists for schema migrations; no deprecation pipeline |
| 199  | MISSING | auth,migration | WP role mapping (built-in + custom) | No WP role map in packages/go/migrate/importer or policy |
| 201  | MISSING | block-editor | Block context (provide / consume) | No blockContext / provider in packages/ts/blocks-editor |
| 202  | MISSING | observability | Integrate Sentry/GlitchTip error tracking | No Sentry/GlitchTip integration in packages/ts or apps/ |
| 203  | MISSING | api,auth,security | Magic link login | No magic-link route in apps/api/cmd/server/main.go; only verify/login/sessions |
| 204  | MISSING | devops,security | ZAP DAST in CI (nightly against staging) | No ZAP workflow in .github/workflows |
| 205  | MISSING | admin,auth | Where you're logged in UI + session revocation | apps/api/internal/auth/sessions/ exposes GET/DELETE; no admin UI page listing sessions |
| 206  | MISSING | plugin-host | Frontend extensions: serve plugin web/ as ES modules + import map composition + SRI | plugin-frontend-host/import-map.ts + sri.ts exist as TS primitives; no Go-side serving of plugin web/ |
| 207  | MISSING | migration | ACF field migration (schema + values, best-effort) | No ACF handling in packages/go/migrate/importer |
| 208  | MISSING | api,security | Audit log tamper-evident HMAC chain | audit/event.go reserves PrevHash field but never populates it (comment says "v1 leaves this nil") |
| 210  | MISSING | block-editor | Block locking + templates | autosave/usePostLock for documents exists; no per-block lock or template system |
| 211  | MISSING | admin,auth,security | Impersonation flow (super_admin) | Audit Severity mentions impersonation but no impersonation flow in packages/go/session or auth |
| 213  | MISSING | block-editor | Paste pipeline (Docs, Word, Notion, Markdown) | No paste-handler in packages/ts/blocks-editor |
| 214  | MISSING | plugin-sdk | Frontend SDK: @host/sdk module surface + slug auto-detection + Trusted Types | @gonext/sdk package.json is a placeholder; build/lint/test scripts stub out |
| 216  | MISSING | worker,auth,security | GDPR export + deletion | No GDPR export/deletion handler in apps |
| 217  | MISSING | docs,security | Incident response runbooks (skeleton) | No runbooks in docs/ |
| 219  | MISSING | migration,devops | 10-site WP corpus + CI verification | tools/migrate-corpus exists but no 10-site fixture or CI job |
| 220  | MISSING | docs,security | Security review checklist for PRs (CONTRIBUTING.md amendment) | CONTRIBUTING.md has security pointer to SECURITY.md; no PR review checklist |
| 222  | MISSING | plugin-host,block-editor | Custom block server-render: WASM↔JS bridge via hook bus (block.render:{slug}) | No block.render hook in packages/go/hooks or abi/hooks |
| 223  | MISSING | cli | CLI: gonext audit tail subcommand | cli/gonext/cmd has init/bench/config/plugin/migrate/theme/revisions; no audit |
| 225  | MISSING | admin | Admin: Privacy settings page | apps/admin/.../settings has general/permalinks/reading/tokens/writing — no privacy |
| 226  | MISSING | plugin-host,observability | Plugin observability ABI (log/metric/event) with cardinality dam | gn_log only; no metric/event ABI or cardinality dam |
| 228  | MISSING | admin,plugin-host | Admin pages: manifest admin_pages[] slot + lazy import + capability-gated routing | No admin_pages slot in plugin manifest or admin routing |
| 229  | MISSING | devops,security | External pentest (annual / pre-launch gate) | No pentest schedule or report in docs/ |
| 230  | MISSING | migration | Plugin replacement guide generator | No plugin-replacement generator in packages/go/migrate |
| 231  | MISSING | cli,migration | gonext migrate CLI subcommands | cli/gonext/cmd/migrate has migrate.go + verify.go + wp.go — needs verification per AC; conservatively MISSING for the full subcommand suite |
| 233  | MISSING | plugin-host,security | Plugin signing: sigstore verification + identity match + air-gapped cosign fallback | No sigstore/cosign in packages/go/plugins |
| 234  | MISSING | admin,migration | Migration admin UI wizard | No migration wizard in apps/admin/src/app/(authenticated) |
| 237  | MISSING | plugin-sdk | Plugin SDK (Go): TinyGo-targeted SDK with hook surface + manifest generator | @gonext/sdk package.json is stub; no TinyGo SDK in packages/go |
| 239  | MISSING | plugin-sdk | Plugin SDK (Rust): wasm32-wasi crate + plugin_init macro | No Rust crate / Cargo.toml in packages |
| 242  | MISSING | plugin-sdk | Plugin SDK (TypeScript via Javy): npm package + tsc→javy build pipeline | @gonext/sdk package.json scripts say "not yet implemented" |
| 247  | MISSING | cli,plugin-sdk | CLI: gonext plugin test (in-process fake host + contract conformance suite) | cli/gonext/cmd/plugin has dev_build/dev_logs/dev_diff but no `test` subcommand |
| 252  | MISSING | test | Add mutation testing (go-mutesting + Stryker) | No mutation testing config in repo |
| 254  | MISSING | devops | Refine CI workflow (stages, sharding, paths-filter, coverage gates) | ci.yml has paths-filter; no sharding, no coverage gate enforcement |
| 263  | MISSING | plugin-host | Hook bus: apply_filters_batch hot-path for N-item filter pipelines | hooks/bus.go has Apply/Do; no Batch variant |
| 273  | MISSING | cli,jobs | Add gonext jobs CLI subcommands (queue, failed, drain, cron, plugin) | cli/gonext/cmd has no `jobs` subcommand |
| 274  | MISSING | plugin-host,security | Registry publishing pipeline: automated scanner + capability-diff gate | No registry-publish pipeline in .github/workflows |

DONE: 47
PARTIAL: 20
MISSING: 92
