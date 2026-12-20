# internal

## Purpose

Go internal packages — the core application logic. Not importable by external Go modules. Contains all business logic, data access, authentication, scheduling, and provider integrations.

## Ownership

Single Go module (`go.mod` at root). Packages follow standard Go conventions.

## Local Contracts

- App bootstrap: `app/app.go` → `Run(ctx)` function
- Domain models: `domain/models.go` (shared across all packages)
- Store interface: `store/store.go` (80+ methods, the persistence contract)
- Audit persistence: local mutations and events share `WithAuditTransaction`; publication outcomes use a durable audit outbox. Deferred jobs/push use `store.AfterAuditCommit` with its transaction-free context. AI completion claims its terminal transition and commits status, generated posts and audit atomically.
- Auth middleware: `auth/auth.go`
- Instagram media delivery (`instagrammedia`) validates the effective team JPEG per destination and requires `INSTAGRAM_MEDIA_BASE_URL` plus a private encryption key. Only the scheduler issues ten-minute grants. REST exposes photo, configuration and unsupported Instagram visibility failures as destination `media_error`.
- Config: `config/config.go`
- OpenAI and Anthropic base URLs accept an optional trailing `/v1` after any proxy prefix. Requests include that version segment once.
- AI context: `aicontext.Build(ctx, store, teamID, opts)` is the only place that composes `domain.AIContext` from store primitives (never in a store backend); callers pick parts via `aicontext.Full()` / `aicontext.Chat()` / `Options{}`. Output is always well-formed: slices non-nil, `Profile` nil (no error) when the team has no brand profile — prompt code must fall back to defaults. Posts carry `TargetAccounts` in both backends
- Embedded frontend: `webui/webui.go` (serves built Vite output)

## Work Guidance

- Follow Go package conventions (package name matches directory)
- Internal packages cannot be imported outside this module
- Use `slog` for structured logging (`logging/logging.go`)
- Security utilities in `security/security.go` (AES-GCM encryption, rate limiting)
- SSE hub in `sse/hub.go` for real-time updates
- New packages should be small and focused
- Tests use standard `testing` package with table-driven patterns
- Cross-boundary contract: push notification deep links are
  `/?team=<id>&section=reviewQueue`, matching the frontend `AppSection` value
- Push (`internal/push`): subscription endpoints are HTTPS-only (rejected with
  `push_subscription_endpoint_https_required`); the default HTTP client is
  SSRF-guarded (dial + redirect resolution restricted to public addresses, own
  `resolver` seam injectable for tests; the public-address test is
  `netguard.IsPublicAddr`); delivery of a batch is bounded by a single `DeliveryTimeout`
  (default 10s) spanning all targets; each target's notification payload
  embeds the user-wide open-review total from `CountUserOpenReviewItems`;
  logs show only the endpoint origin, never the full URL; notification `Topic`
  is `base64.RawURLEncoding(sha256(teamID)[:24])`
- SSRF guard (`internal/netguard`): single source for "is this address
  public" (`IsPublicAddr` denies loopback/private/link-local plus the
  special-use prefixes in `nonPublicPrefixes`, IPv4-mapped forms normalized via
  `Unmap`, NAT64/SIIT/IPv4-compatible IPv6 judged by the embedded IPv4).
  `Policy` = public-only plus admin-allowlisted `host` or `host:port` entries;
  `CheckURL` validates on save, `HTTPClient` guards dial + redirects (DNS
  rebinding) and ignores env proxies. Any outbound call to a user-supplied URL
  must use it
- Public page fetch (`pagefetch`): API URL fetch and RSS article enrichment share initial-URL, redirect, and dial checks. Body limit is 2 MiB, operation timeout belongs to caller, readable extraction is capped by `htmltext`; non-text responses fail.
- AI outbound (`internal/ai`): LLM HTTP clients come from
  `ai.NewHTTPClient`/`ai.NewService(allowedPrivateHosts...)` (netguard policy
  from `AI_ALLOWED_PRIVATE_HOSTS`, redirects never followed); never build a
  plain `http.Client` for a team-configured base URL
- Badge synchronization (frontend → sw.js): the app polls `/v1/me/review-counts`
  when authenticated (cookie session suffices, no stored bearer needed) and
  posts `review-badge` messages with `{total, teams}`; a `total <= 0` closes
  every `review-*` notification (empty `teams` after the last team drops out
  must not leave stale notifications); the async `closeTeamNotifications`/
  `closeAllReviewNotifications` promises are kept alive via
  `event.waitUntil(Promise.all(...))` so an idle-stopped worker cannot strand
  notifications under a cleared badge (E2E asserts the shipped `/sw.js` keeps
  the waitUntil call)
- API review counts (`api/push_subscriptions.go`): a team contributes to the
  badge only if the user holds an assigned role (`UserHasAnyTeamRole` with
  RoleEditor/RoleOwner) and the record is not a viewer membership — viewers
  get no badge for teams they only observe
- Team role checks have no hierarchy: `UserHasAnyTeamRole` matches the stored role exactly. Always pass the complete allowed list — writes need `(RoleEditor, RoleOwner)`, reads `(RoleViewer, RoleEditor, RoleOwner)` — or owners get locked out
- MCP saved-draft scheduling (`schedule_draft`) requires a token bound to the requested team, effective `write:schedule`, and team editor/owner access. The status-guarded review transition, final post validation, optional title/default-text corrections, and audit event share one transaction. Destinations, media, and per-account versions stay attached to the same post ID.
- AI chat post focus (`agenttools`): `ViewSummary` and `get_current_view` describe focused posts by type/id only, with guidance to fetch content via `get_posts` / `search_posts` in the active team. Focus is untrusted context and never authorizes cross-team reads or mutations; no post content is loaded through the view tool.
- AI chat campaign focus (`agenttools`): campaign-format focus is untrusted UI context; saved details come from `get_campaign` bound to the active team. `get_current_view` and `ViewSummary` distinguish visible unsaved editor values from persisted campaign data.
- AI chat post mutations (`agenttools`): `modify_post`, `delete_post`, and the modify confirmation gate load posts through `GetScheduledPost(ctx, in.TeamID, id)`; foreign-team IDs behave like missing posts even when the user belongs to both teams.
- AI chat write gate (`agenttools`): the chat transport proposes a tool for user confirmation when `Tool.Confirm` is set or its `confirmIf` hook returns true (fail closed); `modify_post` is autonomous only for pure content edits of drafts (no `scheduled_at`/`target_accounts` change). `RunConfirmed` accepts only tools with `Confirm` or `confirmIf`. MCP ignores both. Tool output from external sources (e.g. `fetch_url`) must be wrapped with `ai.WrapUntrusted` before it reaches the model
- AI auto-publish (`api/ai_callback.go`): generated posts run through `postservice.Prepare` with the job team after discarding/logging override keys outside the payload targets and winning `ClaimAIJobCompletion`, an atomic terminal status transition that blocks concurrent/retried side effects across replicas; target/validation/insert errors are logged and persisted as a failed job (also sent via SSE), with no successful completion event. Automation success/fallback callbacks verify feed/template ownership and run the same pipeline (drafts skip limits); AI validation failures before insertion retry with template content, preserving target checks. Fallback use remains visible as a failed-job error; insert/link/counter failures never retry post creation. Automation callback errors use fixed job/SSE messages; IDs and driver details stay in logs
- AI schedule-authority downgrade (`api/ai_callback.go`): a successful non-automation draft fallback preserves generated result fields and adds `result.notice = "saved_as_draft_without_schedule_authority"`; job remains `completed` with no error. Persisted job and SSE share the notice; failed/no-post outcomes omit it.
- AI job provenance: `domain.AIJob.Origin` is excluded from JSON; RSS/recurring submissions set `AIJobOriginAutomation`; automation previews set `AIJobOriginPreview` and retain results without completion side effects. Stores default new/legacy rows to `AIJobOriginUser`; completion checks preview provenance before parsing automation metadata and logs/ignores forged automation metadata on user jobs, including restart recovery. Preview submit audit events use `channel=preview`.
- Recurring AI preview accepts validated ephemeral `config.recurrence_json`, `counter_next`, and `announcement_counter_next` overrides; these select the draft occurrence and expand dynamic variables without persisting template changes.
- AI job lifecycle (`aijobs.Manager`): everything that can fail (config, AI context) loads before `CreateAIJob`, so no job is left pending; jobs wait for a global slot (`DefaultMaxConcurrent`, `SetMaxConcurrent`) in `pending`, flip to `processing` on start (SSE via optional `StatusNotifier` on the completer), and are cancellable per job (`Manager.Cancel`, called by the cancel endpoint after marking the job failed); the pending→processing move is conditional (`MarkAIJobProcessing`; a cancelled job never runs); `RunRecovery` (startup + every 5 min, stops with the app ctx) fails `pending`/`processing` jobs older than `jobExecutionTimeout`+margin with `InterruptedMessage` through the completer (automation fallbacks + SSE) — younger jobs may belong to another replica
- AI chat history is client-held and untrusted: `ai.ChatMessagesFromDomain` accepts only `user`/`assistant` roles, folds `AIChatMessage.tool_results` (allowlisted write tools only, sanitized, capped) into the assistant text as `[Tool results: …]`, and `ai.TrimChatHistory` keeps the last 30 messages / 40k chars (limits in `internal/ai/chat.go`), never dropping the latest user turn; every message is capped at 40k chars. The frontend records tool outcomes per assistant message instead of sending full payloads
- The first user in an empty database becomes admin (`UpsertOIDCUser`); test fixtures must burn that slot before creating regular test users
- AI prompts (`ai/prompts.go`): social-media defaults (platform hashtag rules, tone/hook/CTA, language fallback) live only in `ai/defaults.go` and apply only where the brand profile is empty; voice execution and preview share `ai.PrepareVoicePrompt` / `prepareVoicePrompt` for selection, scheduling, refine mode and PII redaction. `params.no_publish` controls completion only and stays out of technical notes to preserve provider-request parity for previews. Voice requests explicitly pass the selected primary account's char limit into the task prompt; campaign and generic prompts retain the team-wide platform minimum (honoring per-account overrides), even with selected targets, matching campaign validation. Truncate user text for prompts/API with `textcount.Truncate` (grapheme-safe, never `s[:n]`)
- RSS voice generation: detect RSS from source fields or `rss_automation` metadata; accept concise source-grounded posts without the generic minimum. Initial/retry prompts use source-supported length with the primary account maximum; maximum limits and lower-limit overrides still apply. Recurring and generic generation retain their validation policies.
- RSS editorial controls: fixed `rss_editorial_goal` selects teaser or supported-key-point summary; `rss_desired_length` guides both initial and retry requests without a minimum. Free-text editorial direction guides angle/tone only when compatible; source facts and per-account maxima stay hard constraints. `auto` keeps legacy guidance.
- RSS factual guidance: all three RSS prompt sections request concrete body details only when supported by non-empty content (including the legacy summary alias); thin/empty bodies use a short title/link teaser. Voice execution logs an empty body once per job, before retries; prompt preview does not log. Scheduler supplies optional fetched article text as untrusted RSS source material.
- Automation prompt metadata: `rss_automation` and `recurring_automation` are excluded from technical notes; keep execution/fallback metadata in the job payload for completion callbacks. RSS skeletons remain wrapped as untrusted source material.
- Context selection: `aicontext.Select` filters knowledge by active-team ownership and saved campaign/explicit RSS IDs, rejecting unavailable IDs. Job submission and prompt/automation previews share this path. Target-platform style examples precede general (`""`, `general`, `all`) examples; other platforms are excluded when targets are known. Item-source factual boundaries remain unchanged.
- Prompt budget (`ai/prompts.go`): knowledge-base section capped at `knowledgeTotalChars` (12000, per source `knowledgeSourceChars` 4000), newest-updated first, with an omitted-count line; style examples selected platform-first with general fallback, then rendered newest first (limit 3). Anthropic requests mark the system block and last tool `cache_control: ephemeral` — keep volatile text out of the system-prompt head. Knowledge-source API limits (20000 chars, 50/team) live in `api/ai_validation.go`
- Post thread (`api/post_thread.go`, `post_thread_cache.go`): `GET /v1/teams/{teamID}/posts/{postID}/targets/{accountID}/thread` fetches replies via `provider.ThreadFetcher` (viewer+, read scope) with the stored `remote_post_id` (`store.GetPublishedTarget`). Read path only: access token decrypt, no token refresh, no refresh token. Successes cached 30 s per team+post+account with singleflight; errors never cached. Response: `replies[]` (never null; `content_warning`, `sensitive`), `truncated`. Errors are plain text + `X-Error-Code`: `not_found` 404, `post_not_published`/`thread_target_unresolvable` 409, `thread_unsupported` 422, `thread_fetch_failed` 502 (upstream detail only in logs, includes provider 429), `internal_error` 500

## Verification

- `go build ./...` must succeed
- `go test ./...` must pass
- `go vet ./...` must pass

## Child DOX Index

- `auth/` — Authentication, authorization, OIDC, feature flags
- `domain/` — Domain models, patch semantics, template variables
- `instagrammedia/` — Team JPEG validation and temporary read grants
- `provider/` — Social media provider integrations (Bluesky, Friendica, Mastodon, Pixelfed, Instagram)
- `pagefetch/` — Guarded public page retrieval for API and RSS scheduler
- `scheduler/` — Background job scheduler, recurring/RSS automation
- `store/` — Data access layer (SQLite + PostgreSQL dual backend)
