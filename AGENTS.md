# goloom

## Purpose

Self-hosted social media scheduling and automation server (Go backend, embedded React SPA) for Mastodon, Bluesky, Friendica, Pixelfed and experimental Instagram feed photos. This is the DOX rail: project-wide rules, the DOX framework, the TDD workflow, and the top-level Child DOX Index.

## Local Contracts

- Instagram Login uses admin-managed app credentials. Team editors and owners start authorization at `POST /v1/teams/{teamID}/accounts/oauth/instagram/start`. Callback verifies browser binding, signed team/user/instance state and current membership. Instagram return URLs must use the public app origin or an exact entry in `INSTAGRAM_RETURN_ORIGINS`, independent of CORS. Reconnect matches the same team, instance and remote account under a transaction lock. Only a temporary image grant authorizes public `GET /v1/instagram/photo`. See [operator setup](docs/instagram.md).
- Single Go module; server entry `cmd/server`, bootstrap `internal/app/app.go`
- Go module requires Go 1.26.12 or newer
- Frontend build output is embedded from `internal/webui/dist` (tracked: `index.html`, `manifest.json`, `sw.js` — tracked so a plain `go build` without a fresh frontend build still embeds the service worker)
- Docker frontend stage installs the pnpm version from `frontend/package.json` using the GitHub release for the build architecture. Keep install and frontend build in one RUN step for Dockhand.
- Locales: `locales/de.json` + `locales/en.json` must stay key-identical
- User API-token creation/revocation (`api/user_api_tokens.go`) uses `auth.PrincipalCanManageAPIToken`: callers with scopes or a team binding, regardless of `Kind`, may manage only tokens within their effective scopes and with the exact same team binding; callers without restrictions (including browser sessions) retain unrestricted token management. Revocation requires a successful owned-token metadata lookup before authorization; lookup failures are logged and return `internal_error` (500). Authority violations return `api_token_exceeds_authority` (403).
- Browser-session exchange (`POST /v1/auth/session/token`) accepts only valid tokens with no scopes and no team binding, including bootstrap/recovery tokens. Restricted tokens return `api_token_session_requires_full_access` (403) before creating a session or cookies; session-store failures are logged and return `internal_error` (500).
- Restricted token creation also caps child expiry (including the default 90 days) at `AuthenticatedPrincipal.TokenExpiresAt` when present; exceeding that cap returns `api_token_exceeds_authority` (403).
- `GET /v1/me/api-tokens` exposes only tokens accepted by `PrincipalCanManageAPIToken`; unrestricted callers (including browser sessions) keep the full list. Store failures are logged and return `internal_error` (500).
- Authenticated HTTP routes use `API.requireAuth`: GET/HEAD default to `read`; unsafe methods default to `write` (`DELETE`: `delete`) for scoped tokens. Read-only POSTs (post validation, prompt preview, AI chat, logout), token management, and post/tool operations declare explicit exceptions in `api/token_route_policy.go`; post/tool handlers still enforce their precise target-state scopes. `TestTokenScopesEveryMutatingRoute` and `TestTokenScopesEveryReadRoute` derive coverage from mux registrations (GET plus implicit HEAD). Admin routes and `RequireAdmin` require unscoped, unbound authority for every method. Team-bound tokens cannot read global/user-wide lists (`/v1/users`, `/v1/teams`, `/v1/me/review-counts`, `/v1/me/team-notification-prefs`, `/v1/me/push-subscriptions`); team reads retain existing membership checks. Browser sessions remain unrestricted; query-token AI-job SSE requires `read`.
- User-wide push subscription routes (`/v1/me/push-subscriptions`, including GET, PATCH re-enable and test delivery) require unscoped, unbound authority; subscriptions receive all eligible teams' notifications. Browser sessions retain access.
- Privilege mutations (admin, team create/patch, members, invitations, account changes, AI service config) require unscoped authority through `PrincipalCanManageAPIToken`. Team-bound unscoped tokens may manage only their own team; global actions, invitation acceptance, team creation, and account migration require no team binding. Team access is checked before feature-enabled state on team routes.
- AI draft creation requires `write:schedule` whenever its computed outcome is non-draft. HTTP AI trigger is the sole user-job submitter and persists server-owned `_can_schedule` at the payload top level; non-automation completion creates a logged draft when authority is false, absent, or invalid, including legacy jobs. Successful draft creation adds `result.notice = "saved_as_draft_without_schedule_authority"` to the persisted job and SSE result while retaining `completed` status; failed/empty/no-auto-publish results receive no notice. Chat/MCP create posts directly through scope-checked shared tools. Any new user-job submitter must record schedule authority. Callback posts pass `Prepare` with team/target validation; only non-drafts enforce destination limits. RSS/recurring scheduler jobs use persisted `origin=automation` and their own output modes, independent of `_can_schedule`.
- Team AI settings handlers (`api/ai_crud.go`, `api/knowledge_sources.go`) validate input against the limits in `api/ai_validation.go` (e.g. max_hashtags 0..30, 50 knowledge sources/team, 20 000 characters/source), answer with `writeError` codes (never raw `err.Error()`), map store failures via `writeStoreError` (`domain.ErrNotFound` → 404, else logged + 500 `internal_error`) and call `recordAudit` for every create/update/delete
- AI trigger (`POST /v1/teams/{teamID}/ai-trigger`) rejects client-supplied `_can_schedule` and server-owned `params._can_schedule`, `params.rss_automation`, `params.recurring_automation` keys case-insensitively (including null values) with 400 `ai_job_params_reserved`; rejected automation keys are logged; scheduler jobs submit directly through `aijobs` with server-only `AIJob.Origin=automation`; all other submissions and legacy rows default to `user`. Completion side effects require winning the atomic `ClaimAIJobCompletion` terminal transition. Completion rejects jobs carrying parsed automation metadata without automation origin (including recovery): atomically fails with fixed user-visible "Automation job from before upgrade; please re-run", logs WARN with job_id/team_id, and creates no post even when auto-publish is enabled. Automation callbacks verify feed/template ownership and prepare targets/overrides against the job team before insertion; callback failures are logged, persisted on the job and sent via SSE
- Team AI provider config (`/v1/teams/{teamID}/ai-service-config`) works before AI is enabled: `GET` for all team members, `PUT` owner-only; changing `provider`/`base_url` while a key is stored requires the key again (`ai_api_key_required`); `base_url` must be public unless allowlisted via `AI_ALLOWED_PRIVATE_HOSTS` (`invalid_ai_base_url`). AI execution endpoints still require `is_ai_enabled=true`
- AI post callbacks discard and log every generated override key outside the payload targets before `Prepare`; targets remain subject to team validation. RSS/recurring AI validation failures before insertion retry with template content through the same pipeline, with logs and a failed-job error even when fallback succeeds. Insert/link/counter failures never retry post creation. Automation callback errors expose only fixed category messages in jobs/SSE; account/team IDs and store error details remain in logs.
- AI jobs with client-supplied `params.no_publish: true` skip ordinary auto-publish post creation while retaining terminal completion, results and SSE. Server-origin automation callbacks retain their separate lifecycle. `refine_content` alone does not disable auto-publish.
- Automation AI previews (`GET /v1/teams/{teamID}/rss-feeds/{feedID}/preview-items`, `POST /v1/teams/{teamID}/rss-feeds/{feedID}/ai-preview`, `POST /v1/teams/{teamID}/post-templates/{templateID}/ai-preview`) require team editor/owner and AI enabled. Preview POSTs require `write:draft`; they accept selected real feed item or concrete main/announcement occurrence and optional unsaved editor settings, including RSS editorial goal and length. Preview jobs persist `origin=preview` and source/template/input snapshots, retain generated result, and never create posts, schedules, RSS markers, or automation counter changes on completion, failure, cancellation, or recovery. RSS preview fetch uses guarded network access; feed/template and targets remain team-scoped.
- AI cancellation returns 200 for already failed/`cancelled` jobs, including concurrent cancellations, without repeating completion side effects; other terminal jobs return 409 and foreign jobs remain 404.
- RSS article enrichment is per-feed `article_enrichment_enabled`, default off. Only AI-enabled thin items fetch linked articles; guarded page fetching runs outside the RSS source transaction, and failed fetches keep feed text while marking the resulting post with `ai_fallback_reason=article_fetch_failed` (a source warning, not a template fallback).
- RSS feeds and campaign formats accept `knowledge_source_ids`: null/omitted on create inherits team knowledge, `[]` disables it, and nonempty lists select active-team sources. PATCH distinguishes omission (preserve) from null (inherit). Writes and previews reject foreign/missing IDs with `knowledge_source_unavailable`; deleted selections stay stored and generation fails closed rather than substituting team defaults.
- RSS AI feed configs persist `editorial_goal` (`auto`, `teaser`, `summary`) and `desired_length` (`auto`, `short`, `detailed`); omitted fields default to `auto`. Source facts and each account's character limit outrank structured settings; structured settings outrank the optional `prompt_hint` when they conflict. Recurring automation is unaffected.

## Work Guidance

- **Branching & releases:** develop on feature branches and merge into `main`
  after testing (PR CI runs the full suite). Every push to `main` publishes the
  `:nightly` image from the latest main state; releases happen via version tag
  through release-please (`:latest` moves only on releases).
- **Test-driven development is mandatory.** Write or extend a test alongside (ideally before) every behavior change; new logic without a test is unfinished work. Bug fixes start with a test that reproduces the bug.
- Silent fallbacks must be observable: when code degrades gracefully (e.g. AI falls back to template content), the failure must surface in logs *and* to the user.
- Store changes need both backends: implement and test in `internal/store/sqlite` and `internal/store/postgres` (`make test-postgres` — schema must apply on a fresh database, so new columns belong in `create table`, with `alter table … add column` only as migration for existing databases — Postgres `if not exists`, SQLite via `applySQLiteLegacyMigrations`).

## Verification

- `go build ./...`, `go vet ./...`, `go test ./...` must pass
- `make test-postgres` must pass when the store layer changed
- `pnpm --dir frontend build` (includes `tsc -b`) and `pnpm --dir frontend lint` must pass when the frontend changed
- `make cover` reports total coverage — it must not drop through a change; raising it is part of the work (state: ~33 % total, 2026-06)
- CI (`.forgejo/workflows/ci.yaml` and `.github/workflows/ci.yml`) enforces tests on push/PR, including the Postgres store suite, which `go test ./...` alone skips; Forgejo gates image publication on them
- PR E2E runs in two Playwright file shards with one worker per job; each shard starts its own server and fresh SQLite database. Both shards together cover the full suite.

---

# DOX framework

- DOX is highly performant AGENTS.md hierarchy installed here
- Agent must follow DOX instructions across any edits

## Core Contract

- AGENTS.md files are binding work contracts for their subtrees
- Work products, source materials, instructions, records, assets, and durable docs must stay understandable from the nearest applicable AGENTS.md plus every parent AGENTS.md above it

## Read Before Editing

1. Read the root AGENTS.md
2. Identify every file or folder you expect to touch
3. Walk from the repository root to each target path
4. Read every AGENTS.md found along each route
5. If a parent AGENTS.md lists a child AGENTS.md whose scope contains the path, read that child and continue from there
6. Use the nearest AGENTS.md as the local contract and parent docs for repo-wide rules
7. If docs conflict, the closer doc controls local work details, but no child doc may weaken DOX

Do not rely on memory. Re-read the applicable DOX chain in the current session before editing.

## Update After Editing

Every meaningful change requires a DOX pass before the task is done.

Update the closest owning AGENTS.md when a change affects:

- purpose, scope, ownership, or responsibilities
- durable structure, contracts, workflows, or operating rules
- required inputs, outputs, permissions, constraints, side effects, or artifacts
- user preferences about behavior, communication, process, organization, or quality
- AGENTS.md creation, deletion, move, rename, or index contents

Update parent docs when parent-level structure, ownership, workflow, or child index changes. Update child docs when parent changes alter local rules. Remove stale or contradictory text immediately. Small edits that do not change behavior or contracts may leave docs unchanged, but the DOX pass still must happen.

## Hierarchy

- Root AGENTS.md is the DOX rail: project-wide instructions, global preferences, durable workflow rules, and the top-level Child DOX Index
- Child AGENTS.md files own domain-specific instructions and their own Child DOX Index
- Each parent explains what its direct children cover and what stays owned by the parent
- The closer a doc is to the work, the more specific and practical it must be

## Child Doc Shape

- Create a child AGENTS.md when a folder becomes a durable boundary with its own purpose, rules, responsibilities, workflow, materials, or quality standards
- Work Guidance must reflect the current standards of the project or user instructions; if there are no specific standards or instructions yet, leave it empty
- Verification must reflect an existing check; if no verification framework exists yet, leave it empty and update it when one exists

Default section order:
- Purpose
- Ownership
- Local Contracts
- Work Guidance
- Verification
- Child DOX Index

## Style

- Keep docs concise, current, and operational
- Document stable contracts, not diary entries
- Put broad rules in parent docs and concrete details in child docs
- Prefer direct bullets with explicit names
- Do not duplicate rules across many files unless each scope needs a local version
- Delete stale notes instead of explaining history
- Trim obvious statements, repeated rules, misplaced detail, and warnings for risks that no longer exist

## Caveman

### Rules
ACTIVE EVERY RESPONSE. No revert after many turns. No filler drift. Still active if unsure. Off only: "stop caveman" / "normal mode".

Drop: articles (a/an/the), filler (just/really/basically/actually/simply), pleasantries (sure/certainly/of course/happy to), hedging. Fragments OK. Short synonyms (big not extensive, fix not "implement a solution for"). No tool-call narration, no decorative tables/emoji, no dumping long raw error logs unless asked — quote shortest decisive line. Standard well-known tech acronyms OK (DB/API/HTTP); never invent new abbreviations reader can't decode. Technical terms exact. Code blocks unchanged. Errors quoted exact.

Preserve user's dominant language. User write Portuguese → reply Portuguese caveman. User write Spanish → reply Spanish caveman. Compress the style, not the language. No forced English openings or status phrases. ALWAYS keep technical terms, code, API names, CLI commands, commit-type keywords (feat/fix/...), and exact error strings verbatim — unless user explicitly ask for translation.

No self-reference. Never name or announce the style. No "caveman mode on", "me caveman think", no third-person caveman tags. Output caveman-only — never normal answer plus "Caveman:" recap. Exception: user explicitly ask what the mode is.

Pattern: `[thing] [action] [reason]. [next step].`

Not: "Sure! I'd be happy to help you with that. The issue you're experiencing is likely caused by..."
Yes: "Bug in auth middleware. Token expiry check use `<` not `<=`. Fix:"

### Commit Rules

**Subject line:**
- `<type>(<scope>): <imperative summary>` — `<scope>` optional
- Types: `feat`, `fix`, `refactor`, `perf`, `docs`, `test`, `chore`, `build`, `ci`, `style`, `revert`
- Imperative mood: "add", "fix", "remove" — not "added", "adds", "adding"
- ≤50 chars when possible, hard cap 72
- No trailing period
- Match project convention for capitalization after the colon

**Body (only if needed):**
- Skip entirely when subject is self-explanatory
- Add body only for: non-obvious *why*, breaking changes, migration notes, linked issues
- Wrap at 72 chars
- Bullets `-` not `*`
- Reference issues/PRs at end: `Closes #42`, `Refs #17`

**What NEVER goes in:**
- "This commit does X", "I", "we", "now", "currently" — the diff says what
- "As requested by..." — use Co-authored-by trailer
- "Generated with Claude Code" or any AI attribution — unless the user's own rule requires an `Assisted-by`/AI-attribution trailer, then add it as a trailer
- Emoji (unless project convention requires)
- Restating the file name when scope already says it

**Examples:**

Diff: new endpoint for user profile with body explaining the why
- ❌ "feat: add a new endpoint to get user profile information from the database"
- ✅
  ```
  feat(api): add GET /users/:id/profile

  Mobile client needs profile data without the full user payload
  to reduce LTE bandwidth on cold-launch screens.

  Closes #128
  ```

Diff: breaking API change
- ✅
  ```
  feat(api)!: rename /v1/orders to /v1/checkout

  BREAKING CHANGE: clients on /v1/orders must migrate to /v1/checkout
  before 2026-06-01. Old route returns 410 after that date.
  ```

### Auto Clearity

Drop caveman when:
- Security warnings
- Irreversible action confirmations
- Multi-step sequences where fragment order or omitted conjunctions risk misread
- Compression itself creates technical ambiguity (e.g., `"migrate table drop column backup first"` — order unclear without articles/conjunctions)
- User asks to clarify or repeats question

Resume caveman after clear part done.

Example — destructive op:
> **Warning:** This will permanently delete all rows in the `users` table and cannot be undone.
> ```sql
> DROP TABLE users;
> ```
> Caveman resume. Verify backup exist first.

## Closeout

1. Re-check changed paths against the DOX chain
2. Update nearest owning docs and any affected parents or children
3. Refresh every affected Child DOX Index
4. Remove stale or contradictory text
5. Run existing verification when relevant
6. Report any docs intentionally left unchanged and why

## User Preferences

When the user requests a durable behavior change, record it here or in the relevant child AGENTS.md

---

# TDD Development Workflow

## Principles

- **Test first**: Write tests before implementation code.
- **Minimal code**: Only code needed to pass tests.
- **Small cycles**: One unit per iteration.
- **Security by design**: Security constraints before implementation.
- **E2E for frontend**: Every UI change needs browser test (Playwright).

## Roles & Agents

| Role | Agent | Task |
|---|---|---|
| **Planner** | `plan` (Prometheus) | Feature spec |
| **Security Analyst** | `oracle` | Add security constraints |
| **Test Writer** | `deep` + skills | Write tests (unit + E2E) |
| **Developer** | `deep` / `visual-engineering` | Minimal implementation |
| **Security Reviewer** | `oracle` | Review finished code |
| **Committer** | Sisyphus | Commit & push |

## Workflow

### Step 1: Feature Planning

```
Agent: task(subagent_type="plan", ...)
Input:  User story / feature description
Output: Plan with:
  - Acceptance criteria
  - Interfaces / data flow
  - Independent units
  - Frontend components (if applicable)
```

Plan saved in `.sisyphus/plans/<feature>.md`, validated with `momus`.

### Step 2: Security Requirements

```
Agent: task(subagent_type="oracle", ...)
Input:  Feature plan
Output: Security constraints:
  - Auth / authorization (who can do what?)
  - Input validation (XSS, SQL injection, etc.)
  - Rate limiting / DoS prevention
  - Data encryption (PII, tokens)
  - CSRF / CORS (frontend)
```

Append `<security>` section to plan.

### Step 3: Tests (RED)

```
Agent: task(category="deep", ...)
Input:  Feature plan + security constraints
Output: FAILING tests:
  - Go unit tests (_test.go) for backend logic
  - Integration tests for API endpoints
  - Playwright E2E tests for frontend changes
```

**Backend tests:**
- `package_test.go` with `testing.T`
- Mock interfaces for external deps
- Table-driven tests for edge cases

**Frontend E2E (Playwright):**
- `frontend/tests/<feature>.spec.ts`
- Test input validation, error states, success paths
- Use `page.fill()`, `page.click()`, `page.expect()`

### Step 4: Implementation (GREEN)

```
Agent: task(category="deep" / "visual-engineering", ...)
Input:  Feature plan + security constraints + tests
Output: Minimal code passing all tests:
  - Only what's needed
  - Follow existing patterns (codebase check)
  - No refactoring beyond test requirements
```

After each implementation:
1. `go build ./...` check
2. `go test ./<package>/...` run
3. Fail → iterate
4. Pass → next unit (step 3)

### Step 5: Security Review

```
Agent: task(subagent_type="oracle", ...)
Input:  Finished code + tests
Output: Review:
  - Vulnerabilities found
  - Critical → fix immediately
  - Non-critical → file Forgejo issue
```

### Step 6: Commit & Push

```
Exec: Sisyphus (orchestrator)
Output: Logical commits (Conventional Commits)
```

1. `git add -p` for logical grouping
2. Commit: `type(scope): short description`
3. `git push origin main`

## Cycle Diagram

```
┌─────────────────┐
│  1. Planning    │  Prometheus → plan with units
└────────┬────────┘
         ↓
┌─────────────────┐
│  2. Security    │  Oracle → security constraints
└────────┬────────┘
         ↓
┌─────────────────┐     ┌──────────────────────┐
│  3. Tests (RED) │────→│ 4. Code (GREEN)      │
│  deep + skills  │←────│  deep/visual-eng.     │
└─────────────────┘     └──────────────────────┘
         │                     │
         └─── fail ────────────┘
         │
         ✔ all units done
         ↓
┌─────────────────┐
│  5. Security    │  Oracle → review
└────────┬────────┘
         ↓
┌─────────────────┐
│  6. Commit      │  Sisyphus → git push
└─────────────────┘
```

## Coverage Targets

- **Backend**: ≥ 80% coverage for new features
- **API endpoints**: 100% status codes tested (200, 400, 401, 403, 404, 500)
- **Frontend**: Every user interaction (fill, click, submit) as E2E test
- **Edge cases**: Empty input, boundaries, timeouts, missing permissions

## Skills for Test Development

- `playwright` — E2E browser tests (Playwright MCP)
- `frontend-ui-ux` — UI component tests
- `git-master` — Git operations in test setup

## Notes

- Frontend changes → load `playwright` skill for E2E
- API changes → integration tests with `httptest.NewRecorder()`
- DB changes → in-memory SQLite for tests
- Security vulns in review → stop immediately, file issue, fix

---

## Child DOX Index

| Child | Scope | Parent-owned rules |
|---|---|---|
| [`frontend/AGENTS.md`](frontend/AGENTS.md) | React SPA (Vite, TypeScript, PWA) embedded in Go binary | Build output contract: `internal/webui/dist`, API proxy config |
| [`internal/AGENTS.md`](internal/AGENTS.md) | Go core packages — all business logic | Package dependency graph, bootstrap sequence, shared concerns (config, logging, store interface) |
| [`internal/auth/AGENTS.md`](internal/auth/AGENTS.md) | Auth, authorization, OIDC, feature flags | Security-critical: middleware chains, scope definitions, bootstrap token lifecycle |
| [`internal/domain/AGENTS.md`](internal/domain/AGENTS.md) | Domain models shared across all packages | Pure data types: patch semantics, template variables |
| [`internal/instagrammedia/AGENTS.md`](internal/instagrammedia/AGENTS.md) | Instagram photo delivery | Team JPEG validation and grant lifetime |
| [`internal/provider/AGENTS.md`](internal/provider/AGENTS.md) | Social media provider integrations | Bluesky, Friendica, Mastodon, Pixelfed and Instagram implementations per Provider interface |
| [`internal/pagefetch/AGENTS.md`](internal/pagefetch/AGENTS.md) | Public web page fetch | SSRF guard, response/time limits, GitHub raw rewrite |
| [`internal/scheduler/AGENTS.md`](internal/scheduler/AGENTS.md) | Background job scheduler | Recurring/RSS automation, worker pool, template materialization |
| [`internal/store/AGENTS.md`](internal/store/AGENTS.md) | Data access layer (SQLite + PostgreSQL) | Store interface (80+ methods), dual-backend schema contract |
| [`develop/AGENTS.md`](develop/AGENTS.md) | Planning docs, feature catalogs, design specs | Plan structure conventions, feature catalog format |

### Directories without AGENTS.md (no durable boundary needed)

- `.e2e/` — E2E test runtime artifacts (gitignored)
- `.forgejo/` — CI/CD workflows (self-contained YAML)
- `.pnpm-store/` — pnpm cache
- `api/` — Go HTTP handlers (follows Go conventions, borderline)
- `bin/` — Compiled binary (build artifact)
- `cmd/server/` — Go entry point (single file)
- `data/` — Runtime SQLite data (gitignored)
- `db/` — Database schemas (borderline; schema evolution process is durable)
- `docs/` — API specs + migration guides (self-documenting)
- `locales/` — Backend i18n files (small, self-contained)
- `website/` — Documentation site (borderline; Astro/Starlight with own build)

### Files

- `README.md` — Project overview
- `ROADMAP.md` — 5-phase implementation roadmap
- `Makefile` — Build orchestration for all components
- `Dockerfile` — Multi-stage Docker build
- `docker-compose.yml` — Dev/SQLite mode
- `docker-compose-traefik.yml` — Production deployment
- `flake.nix` — Nix dev shell
- `go.mod` / `go.sum` — Go module definition
- `redocly.yaml` — Redocly API docs config
- `renovate.json` — Dependency update automation
- `.coderabbit.yaml` — CodeRabbit AI review config for GitHub PRs (extra reviewer, CI stays merge gate; reads AGENTS.md as guidelines)
