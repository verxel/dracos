# DRACOS Feature Port Plan (`konanguyen/DRACOS`)

This document tracks feature ports from two active development forks:

- **`baarai/main`** (`BaaRai/DRACOS` — commit `b5c0bb9`, release `v0.6.0` and PRs `#194`–`#222`)
- **`cskwork/main`** (`cskwork/scopeweaver` — commit `ea57586`, release `v0.9.1`)

*Note: `origin` / `mhtsec/DRACOS` and `cmc/DRACOS` have no commits newer than `HEAD`; there are no remaining features to port from those branches.*

---

## Porting requirements (see `AGENTS.md`)

1. **Frontend (`web/`)**
   - The interface is English-only (`en-US`). Legacy `zh-CN` and `vi-VN` catalog exports remain English aliases for compatibility; keep their key sets in sync with `en-us.ts`.
   - Keep the product term **“Skills”** and Skill names/content in English.
2. **Go backend**
   - Backend API errors, logs, trigger headers, validation errors, and rule-mode responses must be in English. Do not port the `locale/` layer from `cskwork`.
3. **LLM system prompts**
   - Keep prompt bodies unchanged unless explicitly authorized and reviewed. Prompt files include `agent/promptcatalog.go`, `agent/planner.go`, `agent/worker.go`, `agent/goals.go`, `agent/compaction.go`, `agent/wrapup.go`, `agent/retester.go`, `sidequestion/request.go`, `sidequestion/context.go`, and `intercept/prompt.go`.
4. **Validation after each port**
   - Backend: `go build ./cmd/dracos` and relevant package tests (for example, `go test ./server`).
   - Web UI: `cd web && npx tsc --noEmit && git diff --check`.
   - For UI or behavior changes, rebuild with `docker compose up -d --build dracos`, verify in a browser at `http://localhost:8787`, and run the tests available in `tests/`.

---

## Completed baseline (`c9629af`)

- [x] Localized the frontend and translated backend-facing messages to English (`cded6f2` through `56bf0dd`). The current product interface is English-only.
- [x] Core reliability and security fixes (`df8d8b7`, `f3334ab`, `2320361`, `1c189c4`, `4cb687f`):
  - Scrub secret environment variables before spawning child processes (BaaRai `#136`, `#146`).
  - Match `DRACOS_LLM_PROVIDER` case-insensitively (BaaRai `#140`).
  - Populate task metrics in detail responses and freeze deadlines while paused (BaaRai `#92`, `#110`).
  - Report the correct count of assets hidden by malformed-IP warnings (BaaRai `#171`).
  - Make `insert_assets` fail closed when rule reads fail; make `exact_domain` match the full host (cskwork `#63`, `#64`).
  - Send `MCP-Protocol-Version` only after MCP initialization completes (`mcphttp/client.go`).
  - Accept `[model]` / `[Model]` prefixes in interception messages (BaaRai `#159`).
  - Fix duplicate cache-read accounting in daily token charts (cskwork `#16`).
- [x] Add the `opencode-go` provider, UI presets, and default `User-Agent: dracos` (`c9629af`, from cskwork `#47`).

---

## Phase 1: Independent, high-value, low-risk changes

Prioritize small features that require little schema work and do not alter LLM system prompts.

- [x] **1.1 Export Assets as CSV / JSON** (cskwork `#17` — `753fc5c`, `23a0293`, `912c17c`)
  - **Description**: Add CSV/JSON export APIs and an Assets-page export action. Export selected rows or all rows matching the current filters, without the 50-row pagination limit, and preserve complete URLs.
  - **Main files**: `server/assets.go` (or an export handler), `db/assets.go`, `web/src/app/(main)/function/assets/page.tsx`, `web/src/lib/api.ts`, `web/src/lib/i18n/catalogs/{en-us,vi-vn,zh-cn}.ts`.

- [x] **1.2 MCP protocol-version negotiation and Custom Tool proxy-scheme fix** (BaaRai `#132`, `#187` — `44d755f`, `31e56a1`)
  - **Description**: Negotiate the Streamable HTTP MCP version (`2025-11-25`, falling back to `2025-06-18`) and prevent duplicate `http://` prefixes for custom HTTP tools using `use_recording_proxy`.
  - **Main files**: `mcphttp/client.go`, `mcphttp/client_test.go`, `server/customtool.go`.

- [x] **1.3 Per-profile `User-Agent` and `llm_max_concurrent`** (BaaRai `#155` — `9bf5d81`; cskwork `#14` — `8c67daf`)
  - **Description**: Configure a per-profile `user_agent` (up to 256 bytes; empty uses `dracos`) and limit simultaneous LLM requests per profile with `llm_max_concurrent`.
  - **Main files**: `db/config.go`, `db/settings.go`, `agent/provider.go`, `llmpool/`, `server/server.go`, `web/src/app/(main)/system/llm/page.tsx`, `web/src/app/(main)/system/settings/`.

- [x] **1.4 Notification limits and Feishu digest payload splitting** (BaaRai `#170`, `#172`, `#173`, `#174` — `cf0b0c1`, `3b6eb2f`, `9b7276d`, `b847867`)
  - **Description**: Add `notify_summary_max_runes` (0–4000, default 120) and `notify_assets_max_shown` (0–50, default 3) to `/api/settings` and System → Notifications. Split Feishu digest payloads by actual size (<16 KB), and correct hidden-asset counts.
  - **Main files**: `notify/`, `db/settings.go`, `server/notify_api.go`, `web/src/app/(main)/system/notify/page.tsx`.

- [x] **1.5 `host:<name>` scope, `fuzzy_domain` boundaries, and atomic `prove_goal`** (cskwork `#42`, `#50`, `#65` — `77842b4`, `82c3c8a`, `8990040`)
  - **Description**: Support exact-host company scope in addition to domain scope; match `fuzzy_domain` at complete DNS-label boundaries; and write proof edges and goal status in one transaction.
  - **Main files**: `db/company_scope.go`, `db/asset_intercept_match.go`, `db/task_scope.go`, `agent/tools.go`, `web/src/app/(main)/function/companies/`.

- [x] **Chrome/Edge DRACOS Traffic Capture extension and `POST /api/traffic/ingest`** (BaaRai `#33` — `d8f47d4`)
  - **Description**: Add a traffic-ingest endpoint (up to 50 records per batch, 256 KiB maximum body per record) and a Manifest V3 browser extension using `chrome.debugger` Network APIs. It can forward operator browser traffic to the local traffic store.
  - **Main files**: `extension/{manifest.json,background.js,popup.html,popup.js}`, `traffic/external.go`, `server/traffic_ingest.go`, `server/server.go`.

---

## Phase 2: System security, secret encryption, and command interception

- [x] **2.1 Harden authentication, setup token, login rate limit, and separate `jwt.key` volume** (BaaRai `v0.5.0`, `v0.5.1`, `#137`, `#149`, `#150`; cskwork `v0.2.0`)
  - Generate a one-time `setup_token` when no admin password exists and require it at `/setup` and `POST /api/auth/init`.
  - Rate-limit `POST /api/auth/login` per IP (10 attempts/minute, progressive blocking up to 15 minutes) with `DRACOS_TRUSTED_PROXIES`.
  - Require passwords of at least 12 characters and fail closed with HTTP 503 if the database read used for authentication fails.
  - Hide the version from unauthenticated `GET /api/health` responses.
  - Support `DRACOS_JWT_KEY_DIR` for storing `jwt.key` in a separate volume, preserving sessions across container rebuilds.
  - **Main files**: `server/auth.go`, `server/rate_limit.go`, `server/server.go`, `cmd/dracos/main.go`, `docker-compose.yml`, `Dockerfile`, `web/src/app/(auth)/setup/page.tsx`.

- [x] **2.2 Encrypt PostgreSQL secrets at rest** (BaaRai `#213`, `#216`, `#217`, `#218` — `adf4b6d`, `5aab3d3`, `b74ff21`, `5122baa`)
  - Encrypt LLM API keys and profile proxies, MCP headers/environment, notification settings, search keys, global proxy settings, custom-tool `exec` specs, and evidence snapshot heads.
  - Prevent misuse of `__masked__` values when changing MCP, notification, or custom-tool destinations.
  - **Main files**: `db/secrets.go`, `db/config.go`, `db/settings.go`, `db/tools.go`, `db/finding_traffic.go`, `server/server_mgmt.go`, `server/customtool.go`.

- [x] **2.3 Command interception enhancements: `decided_by`, `argv` prefix rules, and closed-question judge** (BaaRai `#159`, `#165`, `#208`, `#210`, `#211`)
  - Store/filter the approval decision maker (`human`, `rule`, `model`, `system`) and backfill existing records.
  - Support `match_type=argv` and an “Always allow pending Bash prefix” control with a built-in denylist for dangerous interpreters.
  - Add a closed-question mode for the LLM judge, failing closed to `ask`.
  - **Prompt review required** for changes to `intercept/prompt.go`.
  - **Main files**: `db/intercept.go`, `db/schema.sql`, `intercept/intercept.go`, `intercept/argv.go`, `server/intercept_api.go`, `web/src/components/approval-records.tsx`, `web/src/app/(main)/system/intercept/page.tsx`.

---

## Phase 3: Task management, credentials, finding verification, and worker-output cleanup

- [x] **3.1 Per-task test-credential vault** (BaaRai `#3`, `#130` — `c177ab9`, `00f5d8c`)
  - Add `task_credentials`, credential APIs, task-creation inputs, and a Credentials tab with masked/reveal/copy controls.
  - Add `save_task_credential` and `list_task_credentials` tools. An empty password can represent an account registered by an agent and saved afterward.
  - **Main files**: `db/task_credentials.go`, `db/schema.sql`, `agent/tools_creds.go`, `agent/toolcatalog.go`, `server/task_credentials.go`, `web/src/app/(main)/function/tasks/detail/_tabs/credentials-tab.tsx`, `web/src/app/(main)/function/tasks/page.tsx`.

- [x] **3.2 Retract or permanently delete completed worker output** (cskwork `#62`, `#73` — `v0.9.0`)
  - Support deletion of completed intents (`done`, `blocked`, `exhausted`, `stopped`) with a required reason.
  - **Retract (soft delete)** retains history and marks the result as withdrawn in planner context and graph views.
  - **Permanent delete (hard delete)** removes the intent and nodes proven only by it, with row locking against concurrent workers, compaction, and reruns.
  - **Main files**: `db/exploration.go`, `agent/tools.go`, `agent/planner.go`, `server/orchestration.go`, `web/src/app/(main)/function/tasks/detail/_tabs/sessions-tab.tsx`.

- [x] **3.3 Verified Findings system** (BaaRai `#162`, `#163`, `#164`, `#169`, `#193` — `v0.6.0`)
  - Add `poe_level` (0–4), `verification_status` (`verified`, `unverified`, `blocked`, `not_assessed`, `false_positive`), and `verification_note`.
  - Check evidence quotes (at least 8 characters) against linked HTTP response bodies, including gzip/deflate decompression up to 4 MiB.
  - Promote findings to `verified` when retests return `reproduced` or `fixed`.
  - Add optional `counterevidence` and `confidence_rationale` to `report_finding` and the finding detail page.
  - Display verification badges, filters, and notes in Findings.
  - **Prompt review required** for changes to the retester prompt.
  - **Main files**: `db/findings.go`, `db/schema.sql`, `agent/finding_recorder.go`, `agent/finding_workflow.go`, `agent/retester.go`, `server/findings.go`, `web/src/app/(main)/function/findings/`.

- [x] **3.4 Intent claim lease and fencing** (BaaRai S3c `#176` — `7ccae15`)
  - Add a 15-second heartbeat, 90-second TTL, and `owner_token` to prevent a stale worker from overwriting results after its intent is reassigned.
  - **Main files**: `db/exploration.go`, `db/schema.sql`, `server/engine.go`.

---

## Phase 4: Chat controls, document paste, and LLM providers

- [x] **4.1 Advanced chat controls, document paste, and standalone findings** (cskwork `#29`, `#30`, `#32`, `#80` — `v0.6.0`)
  - Message queue (`/queue`: add/edit/reorder/pause/resume/cancel), live steering (`/steer`), retry (`/retry`), editing previous messages, and conversation branching (`/branch`).
  - Inspect and compact context manually (`/context`, `/usage`, `/compress`), retaining recent turns and filtering NUL characters when saving snapshots.
  - Paste files from the clipboard and automatically convert text over 3,000 characters into an attachment.
  - Save findings from standalone pentest conversations directly to Findings and read them in later turns.
  - **Main files**: `chatstate/`, `db/chat_*.go`, `db/schema.sql`, `agent/chat_*.go`, `server/chat_*.go`, `web/src/app/(main)/chat/`.

- [x] **Native Ollama support, zero-egress `local_llm_only`, and cloud-economy templates** (cskwork `#22`, `#25`, `#27`; BaaRai `#128`)
  - Add a native Ollama provider via `/api/chat`, including streaming, tool calls, thinking, `num_ctx`, `keep_alive`, installed-model listing, GPU-memory display, and request-slot prioritization.
  - Add optional `local_llm_only` policy (`llmnet/`) to restrict LLM connections to loopback and trusted CIDRs, block redirects/proxies/web search/auto-update, and support OpenAI-compatible Ollama.
  - Add provider presets and token-cost accounting for cache reads/writes and reasoning.
  - **Main files**: `ollama/`, `llmnet/`, `agent/provider.go`, `llmpool/`, `server/llm_*.go`, `web/src/app/(main)/system/llm/page.tsx`.

- [x] **EUR cost ledger and LLM rotation by intent** (BaaRai `#71`, `#74`, `#111`, `#114`)
  - Configure token pricing per LLM profile and calculate `cost_eur` per task/call.
  - Rotate profiles per intent (`llm_rotate`) and escalate to the next profile after repeated errors.
  - Add a Task Outcome summary card.
  - **Main files**: `db/llm_usage.go`, `llmpool/`, `server/cost_ledger_test.go`, `server/engine.go`, `web/src/app/(main)/function/tasks/detail/`.

---

## Phase 5: Recon integrations, scan-result ingestion, budgets, and agent controls

- [x] **5.1 Structured scan-result ingestion: `ingest_scan_output` and `ingest_bbot`** (BaaRai `#199`, `#200`, `#214`, `#215`, `#222`)
  - Add worker tools to parse supported scan-result formats and record normalized assets/facts without loading entire files into model context.
  - `ingest_scan_output` supports formats including nmap XML and JSONL outputs from selected tools.
  - `ingest_bbot` separates in-scope events from out-of-scope intelligence and strips URL userinfo.
  - **Main files**: `agent/scan_ingest.go`, `agent/scan_ingest_tool.go`, `agent/bbot_ingest.go`, `agent/bbot_ingest_tool.go`, `agent/tools_insert.go`.

- [x] **5.2 Coverage ledger and hierarchical run budgets** (BaaRai `#206`, `#207`)
  - Add `record_coverage` and the `coverage_ledger` table with outcomes such as `reported`, `no_issue_found`, `ruled_out`, `not_applicable`, and `needs_follow_up`.
  - Add optional task → intent → planner-round budgets, disabled by default, and stop expansion when a budget is exhausted.
  - **Main files**: `db/coverage_ledger.go`, `agent/coverage_ledger.go`, `agent/budget.go`, `server/engine_budget.go`.

- [x] **5.3 Egress Governor, noise profiles, and lexical tool RAG** (BaaRai `#204`, `#205`, `#212`)
  - Add host-level rate/concurrency controls, jitter, retry backoff, duplicate-GET coalescing, and optional noise profiles for platform-managed HTTP traffic.
  - Add optional `DRACOS_TOOL_RAG` filtering to retain core tools and the most relevant bound tools.
  - **Main files**: `egress/egress.go`, `agent/webfetch.go`, `agent/noise_profile.go`, `agent/toolrag.go`.

- [x] **5.4 Target Gate and agentic safety guards** (BaaRai `#166`, `#177`–`#186`, `#189`, `#190`, `#194`–`#198`, `#203`)
  - Frame untrusted tool output and agent-derived data; assign fact provenance server-side and restrict goal proof to observed facts.
  - Prevent goal completion while goals remain open and apply built-in deny rules to planner/main-agent tools.
  - Add `target_pins` and a pinned dialer to validate destinations and redirects for supported HTTP clients.
  - **Main files**: `agent/untrusted_boundary.go`, `agent/untrusted_prompt.go`, `agent/data_envelope.go`, `intercept/target_*.go`, `db/target_pins.go`, `server/target_gate_*.go`.

---

## Phase 6: Ecosystem, Docker toolbox, Skills, and adapters

- [x] **6.1 Add Skills and package the recon toolbox in Docker** (BaaRai `#55`, `#77`, `#112`, `#113`, `#118`, `#188`)
  - Add Skill packs under `skills/`, including `bbot-recon`, `php2shell`, `codeaudit`, `api-security`, `edr-bypass-re`, `patch-diff`, and `rea`.
  - Pin and checksum selected toolbox dependencies; update Norma for process-memory monitoring and UTF-8-safe truncation.
  - **Main files**: `skills/`, `Dockerfile`, `norma/`, `scripts/backup.sh`.

- [x] **6.2 External adapters for Claude Code, Codex, and Pi** (cskwork `#1`, `#57`, `#60`, `#66`)
  - Add `adapters/agent/`: a stdio MCP server for Claude Code/Codex and a Pi extension for reading task/coverage/finding state and controlling tasks through the authenticated API.
  - Optionally add `opencodesdk/` and `adapters/opencode-sdk/` after reviewing the `zod` dependency issue (cskwork `#67`).
  - **Main files**: `adapters/agent/`, `opencodesdk/`, `adapters/opencode-sdk/`.

---

## Suggested implementation order

1. Start with Phase 1 (1.1–1.6), validating each independent change in a small batch.
2. Continue with Phases 2 and 3: authentication/secret hardening and task/finding lifecycle features.
3. Then select larger systems from Phases 4–6 according to project needs.
