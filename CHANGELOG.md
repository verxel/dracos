# Changelog

Important changes to this project are recorded in this file, following
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

> **Language note**: entries up to and including 0.3.15 were written in Simplified
> Chinese and are kept as-is for history. From 0.4.0 onward every new entry is
> written in English (see AGENTS.md, "Changelog").

## [Unreleased]

### Added

- **English-only source tree**: translate the remaining Simplified Chinese
  comments, prompts, error messages, test descriptions, scripts, and docs to
  English across the server, database, notification, interception, side-question,
  self-update, traffic, web, and skills code. Byte-exact fixtures, legacy
  migration matchers, and protocol markers are retained where translating them
  would change behavior.
- **English agent source reference**: add `agentstranslated/`, an English-language
  mirror of the agent-related source trees (`agent/`, `adapters/agent/`, and
  `norma/`). Chinese comments, prompts, tool descriptions, messages, and test text
  are translated in place while code structure, identifiers, and keys are
  preserved. One UTF-8 byte-boundary test fixture is deliberately kept in
  Chinese because its three-byte characters are required by the test.
- **Translated agent sources applied in place**: copy the English versions from
  `agentstranslated/` into `agent/`, `adapters/agent/`, and `norma/` so the live
  source trees use translated comments, prompts, and messages. No code
  structure, identifiers, or keys were changed.
- **DRACOS rebrand**: apply the DRACOS name and assets across the app, login,
  extension, startup output and built binaries. New `DRACOS_*` configuration
  takes precedence, while DRACOS/SCOPEWEAVER variables, login name, cookies and
  protocol markers remain accepted where needed for existing deployments.
  Build/install/update documentation and scripts now prefer DRACOS names while
  retaining existing database and Compose identifiers for data compatibility.
- **English-only interface**: English is now the sole UI locale and the
  language pickers have been removed. Legacy locale cookies resolve to English;
  the old locale catalog exports remain aliases for compatibility. Translate
  UI fallback labels, validation messages, and implementation comments while
  preserving legacy identifiers needed to read existing data.
- Translate the completed feature-port roadmap and update repository guidance
  for the English-only frontend and `cmd/dracos` build path.

### Changed

- Rename every remaining legacy identifier to DRACOS, including environment
  variables, the database name, tool names, package names, configuration,
  docs, and references. New deployments use `DRACOS_*` configuration only.

### Removed

- Remove the self-update subsystem entirely: the `selfupdate/` package, the
  `/api/update/*` handlers, `update.sh`, and all related imports and startup
  wiring. The app no longer downloads or replaces its own binary.
- Drop the old upstream module identities: the module path is now
  `github.com/verxel/dracos`, and the nested `norma` module is
  `github.com/verxel/dracos/norma`. No `konanguyen/DRACOS` or `Autumn-27`
  imports remain.
- Remove the `agentstranslated/` reference mirror. Its English translations were
  already merged into `agent/`, `adapters/agent/`, and `norma/`, so the duplicate
  tree is no longer needed in the deployment repository.

### Reliability

- Update the local localization smoke test to expect the DRACOS brand.
- Fix the pre-existing `agent/promptcatalog.go` raw-string syntax error so the
  Go backend builds, and align agent test expectations with the English prompts.
- Apply `gofmt` to two comment-indentation regressions in `db/finding_assets.go`
  and `notify/render.go`.
- Reduce residual Chinese test fixtures by replacing byte/rune-width CJK literals
  with non-Han three-byte UTF-8 runes where byte counts and assertions are
  unchanged, and anglicize stale Chinese doc paths in comments.
- Translate the remaining Chinese test descriptions, comments, and failure
  messages in `db/asset_intercept_match_test.go`.
- **UTF-8 truncation test fixtures**: use a non-Chinese three-byte UTF-8 character
  (`€`) in the output-truncation tests so they keep exercising multibyte rune
  boundaries without any Chinese text in the source tree.
- **Automatic self-update disabled**: remove the in-app update controls and API
  routes, and skip update bootstrap during startup. Existing deployment data and
  manual build/update scripts are unchanged.

### Security

- Scrub DRACOS/legacy LLM API-key environment variables after startup so child
  processes do not inherit them.

## [0.4.0] - 2026-11-15

### Platform integration (PLAN phases 1-6 fully landed)

#### Added

- **Asset target approval gate (Target Gate)**: opt-in per task/conversation. Tool-call
  targets are resolved and checked against approved pins (`target_pins`, per task or
  conversation, revocable); every redirect hop of WebFetch, the custom http tool and the
  enrich probe, and every actual connection they make, is re-checked through
  `RedirectCheck`/`PinnedDialer`, so DNS changes cannot bypass an approved address.
- **Agentic prompt-injection defenses**: tool output is framed as data between
  nonce-tagged markers by default (`DRACOS_UNTRUSTED_BOUNDARY=0` disables); the planner
  and compactor get code-owned untrusted-data rules and a goal anchor; agent-derived
  fields (worker output, finding details, non-operator hints, facts, digests) are framed
  in per-message nonce envelopes; hints record their writer, so an agent-written hint is
  never mistaken for an operator instruction.
- **Tighter goal proof**: `prove_goal` accepts only facts with confidence=observed whose
  source is not target_response; `goal_met` refuses while goal nodes are open; the
  built-in deny rules now apply to the planner and the main agent as well.
- **Scan ingestion**: `ingest_scan_output` gains the subdive-json format (paired with
  this repo's preinstalled subdive v1.0.0 deep subdomain enumerator, SecLists 20k
  wordlist baked in, no venv needed) alongside nmap XML, nuclei, httpx and ffuf: one
  subdomain asset per resolved name plus one provenance-carrying fact.
- **External control adapter**: `adapters/agent/` ships a stdio MCP server (Claude Code /
  Codex) and a Pi extension with eight tools, read-only by default, writes opt-in,
  driving the platform through the authenticated HTTP API.
- **Recon toolbox in the image**: nuclei / httpx / subfinder / katana / ffuf / dalfox /
  sqlmap all pinned and downloaded with SHA256 verification from their own releases;
  bbot venv preinstalled; new skills (php2shell, codeaudit, api-security, edr-bypass-re,
  patch-diff, rea, subdive-recon).
- **Backup script**: `scripts/backup.sh` runs pg_dump inside the postgres container with
  rotation and an optional data archive.
- **External adapters' response size caps, timeouts and credential redaction** carry
  over from the adapter port.

#### Security

- **JWT signing keys bound to the password hash** (HMAC-SHA256): any password change —
  API, reset-password.sh, or a direct DB edit — immediately invalidates every token
  issued before it; out-of-process resets take effect within a 2-second cache window.
- **CORS tightened**: same-origin by default; cross-origin browser access is now an
  `DRACOS_CORS_ORIGINS` allowlist (previously `*`).
- **Intercept rule reads fail safe**: the main gate routes to human confirmation and the
  built-in deny floor blocks the call when the store cannot be read — a transient DB
  error no longer silently lifts the whole interception layer.
- **URL-embedded credentials never reach the database**: asset URLs, scan ingestion and
  archive restores strip userinfo uniformly.

#### Reliability

- **Guarded agent hooks**: PromptOverride/ToolAugment/ToolResolve and the wrap-up and
  finding-traffic hooks are lock-guarded — server wiring can run while agents render
  prompts or assemble tools.
- **System prompt caching**: the cache boundary is reported even without a deferred-tools
  block (Anthropic prefix caching saves the system prompt on every request).
- **Tool-name case-drift aliases**: CamelCase built-ins register lowercase/snake aliases
  so a drifted model spelling still reaches the handler.
- **UTF-8-safe truncation and a per-task process-tree RSS watchdog** (norma): CJK output
  is no longer cut mid-rune; `NORMA_TASK_RSS_MB` (default 4096) kills runaway process
  groups.
- **Web**: report load failures are distinct from an empty report and retryable; the
  main-agent console falls back to polling when SSE is buffered or dropped; the sidebar
  auto-collapses at tablet widths; the skills tree is keyboard-operable.

### CI

- New `ci.yml`: Go build/vet/test against a PostgreSQL service plus web tsc/vitest and
  the i18n key-parity guard on every push and PR; `release.yml` keeps building five
  platforms on v* tags.

## [0.3.15] - 2026-10-07

### Interception

#### New Features

- **Added a built-in interception rule for "deletion-related API paths"**: Previously, the built-in HTTP destructive-action rule only recognized the `DELETE` **method**. However, many applications trigger deletion operations via `GET` or `POST` requests—for example, a call like `curl 'http://t/api/user/delete?id=1'` could actually delete target data. We have now added a `deny` rule that covers paths containing `/delete`, `/del`, `/remove`, `/unlink`, `/erase`, or `/destroy` (the verb must be followed by a delimiter, ensuring that paths like `/delivery`, `/details`, or `/delta` are not incorrectly blocked). This rule will be automatically applied to existing instances upon upgrade; it can be disabled or deleted under **System → Command Interception**.
- **Separate tracking for token consumption in "Model Fallback Approval"**: Previously, token usage for approval-based model calls was not tracked independently, making it difficult to estimate actual consumption. Now, this usage is tracked separately. A new usage card has been added below the "Model Fallback Approval" toggle in **System → Command Interception**, displaying cumulative statistics—including call count, input/output tokens, and cache read/write operations—along with a mini bar chart showing daily consumption over the past 30 days.

### Vulnerability Notifications

#### New Features

- **Support for pushing vulnerability findings to IM platforms**: A new **System → Notification Push** page allows you to send vulnerability scan results to various channels, including **DingTalk, Lark (Feishu), WeCom (Enterprise WeChat), generic Webhooks, Telegram, and Email**. You can configure multiple instances for each channel type, with independent settings for activation status, rate limiting, and filtering rules.
- **Real-time vs. Summary push modes**: In "Real-time" mode, each finding is sent individually as it is detected. In "Summary" mode, findings are aggregated over a global interval (default: 30 minutes) and sent as a single message, which includes the total count of new findings and their severity distribution. To achieve a setup where "high-risk" vulnerabilities are sent in real-time while others are summarized, you can simply create two separate notification configurations.
- **Filtering rules based on four dimensions**: You can filter by minimum severity level, specific tasks or assets, keywords (inclusion/exclusion for vulnerability types, with exclusion taking precedence), and whether to receive notifications regarding changes to remediation/disposition status (disabled by default). Messages include a "View Details" button. The target URL is determined by the global "callback URL" configuration; if left blank, no button is displayed.
- **Delivery History and Manual Retries**: Tracks the status, attempt count, failure reason, and associated channel for each delivery, with filtering options by channel and status. Failed deliveries can be retried with a single click (which resets the retry counter).
- **Masked Display of Channel Credentials**: Sensitive data—such as Webhook URLs, signing keys, Bot tokens, and SMTP passwords—is displayed in a masked format (showing only a suffix). Submitting the form without changing these fields preserves the existing values, while clearing the input box deletes the corresponding field.

#### Resolved Issues

> These findings emerged from a security audit conducted after the initial feature release. Each issue was reproduced, patched, and verified through regression testing.

- **Fixed a bypass vulnerability where credentials could be exposed by modifying the target URL (Critical)**: Previously, the configuration merge logic retained existing database values ​​for any fields omitted from an update. An attacker could change the target URL while omitting the credentials, causing the server to silently transmit the actual, stored credentials to an arbitrary destination. The system now requires an explicit action for every credential field whenever the target URL is modified: either provide a new value or explicitly clear the field.
- **Fixed a lack of escaping for untrusted content in Markdown-based channels**: Vulnerability titles, summaries (generated by models), and asset URLs (from scan results) were previously rendered without escaping. This allowed for the injection of clickable external links in platforms like DingTalk, WeCom, and Lark. Furthermore, image syntax could trigger the client to fetch external resources, potentially leaking the reader's IP address. All such content is now sanitized by flattening it into a single line and escaping Markdown special characters. This sanitization occurs at the final rendering stage for each specific channel, rather than within the shared title-generation function.
- **Fixed an SSRF vulnerability in delivery endpoints**: Previously, the system allowed deliveries to loopback addresses, internal network ranges, and cloud metadata services. Additionally, the first 200 bytes of any error response were captured in the `last_error` field and displayed in the delivery history, creating a "semi-blind" data exfiltration primitive. Security measures are now applied during the **dialing phase**. This includes protection against DNS rebinding and the rejection of cross-host redirects. For loopback and link-local addresses, the `DRACOS_NOTIFY_ALLOW_LOCAL=1` flag must be explicitly set; however, RFC 1918 private network addresses remain permitted (as self-hosted SMTP relays are common within internal networks).
- **Fixed credential leakage via error messages**: Previously, sensitive credentials—such as DingTalk `access_token` values, WeCom `key` parameters, and Telegram bot tokens—were embedded in URLs. If a delivery attempt failed, the full URL would inadvertently appear in `last_error` fields, delivery history logs, server-side logs, and front-end notifications. These have now been sanitized: only the `scheme://host` portion and the underlying cause of the error are retained.
- **Fixed silent loss of alerts occurring when a batched summary message is truncated and the entire batch is incorrectly marked as "delivered"**: Previously, truncated vulnerabilities would vanish—appearing neither in the delivered message nor in the failure list—even though the delivery history falsely indicated success. The system now ensures that only the vulnerabilities actually included in a specific message are marked as delivered. Any remaining vulnerabilities are returned to the queue for inclusion in the next message (without consuming retry attempts), and the message header now explicitly indicates how many additional items will follow in the next batch.
- **Fixed silent failure of filters caused by typos in the minimum severity threshold**: Previously, a typo (e.g., writing `hgih` instead of `high`) would result in an unknown severity level with an ordinal value of 0. This caused the filter logic to default to "always true," meaning that instead of receiving only high-severity alerts, users would receive *all* vulnerabilities. The system now validates the input value against a list of allowed options during the configuration save process.
- **Fixed an issue where `rate_per_min = 0` (disabling rate limiting) was ineffective**: The database layer was silently overwriting an explicit `0` with a default value, causing rate limiting to remain active when the user intended to disable it. The default value is now applied at the API interface layer only when the field is omitted.
- **Fixed an issue where "digest" (summary) channels completely bypassed the token bucket rate limiter**: Previously, `rate_per_min` had no effect on digest-mode deliveries. Now, the number of items included in a digest is constrained by both the current round's quota and an in-memory upper limit.
- **Fixed an issue where failure handling was based on the maximum retry count for the entire batch, causing new alerts to be penalized by older ones**: Previously, if an older alert had already been retried twice, the entire batch—including brand-new alerts—would be marked as "failed," causing the new alerts to be permanently lost without ever having been attempted. The system now evaluates each alert individually.
- **Fixed an issue where alerts that failed to parse during the snapshot rendering phase were silently marked as "delivered"**: Previously, such items were skipped during rendering but still counted as "delivered" as part of the overall batch. Now, these items are explicitly marked as "failed," with the reason for the failure provided.
- **Fixed an issue where the number of alerts delivered per round could exceed the lease duration**: In multi-instance deployments, alerts with expired leases could be re-acquired by another instance, leading to duplicate deliveries and an incorrect, double-incremented retry count. The per-round limit is now derived by working backward from the "lease duration" and "single-timeout" parameters, with assertions in place to enforce the fixed relationships between these constants.
- **Fixed Telegram truncation issue where HTML entities could be split**: Previously, truncation logic only avoided splitting HTML tags; it failed to account for partial HTML entities (e.g., `&amp;`), which could cause the parser to reject the *entire* message. The logic now avoids splitting both tags and entities.
- **Fixed email delivery logic that misclassified transient SMTP failures as permanent**: Previously, all 4xx-series SMTP responses (such as `450` "greylisting" errors) were treated as permanent failures. This meant that any server employing greylisting would cause every notification attempt to fail immediately. The logic now distinguishes based on the first digit of the SMTP response code: 4xx errors are treated as retryable, while 5xx errors are treated as permanent failures.
- **Fixed an issue where submitting nested structures could result in "masking sentinels" being persisted to the database**: For object fields like `webhook.headers`, masking must be applied to the entire object. Previously, if a masking sentinel was injected into a nested object, it would be stored as an actual value, causing authentication to fail silently. Such submissions are now explicitly rejected.

#### Design Notes

- **Vulnerability logging uses a single "blind" `INSERT` within a transaction**: `notification_events` are written within the same transaction as the vulnerability itself, ensuring atomicity. This `INSERT` operation deliberately avoids querying channel configurations or executing user-defined filter rules. It is also wrapped in a `SAVEPOINT`—otherwise, a misconfigured filter rule could abort the entire transaction, preventing a high-severity vulnerability from being recorded.
- **Delivery tasks use a "lease" mechanism rather than long-running transactions**: Rows are acquired using `FOR UPDATE SKIP LOCKED`, marked as `sending`, and assigned a `next_attempt_at` timestamp in the future (acting as a lease). No database locks are held during the actual delivery process. If a process crashes, the affected rows will be automatically re-acquired once their lease expires, ensuring self-healing without the risk of infinite retry loops.
- **Rate limiting does not consume the "retry budget"**: The available quota for the current round is calculated using a token-bucket algorithm, and only that number of tasks is acquired for processing. Reversing the order caused delivery attempts blocked by rate-limiting to still count toward the retry limit; consequently, the three-attempt budget would be exhausted by mere waiting, leading to a final failure.

### Test Infrastructure

#### Fixed Issues

- **Resolved an issue where test assets and company ICP associations persisted indefinitely due to incorrect cleanup ordering**: Previously, `defer d.Close()` executed before `t.Cleanup` upon function return. This meant cleanup operations were attempted on already-closed connections, and the resulting errors were discarded. As a result, test assets and company records remained in the database, causing other test cases—which rely on asset-count assertions—to fail unexpectedly. The logic has been updated to register the connection-closing step within `t.Cleanup` (ensuring it runs in the correct sequence), and cleanup failures are now explicitly surfaced.

### Traffic

#### New Features

- **Enhanced traffic list with content search, filtering (by path, status code, or response length), and column sorting**: Users can now filter by **response content** (via full-text indexing), **path**, **status code** (exact matches or ranges like `2xx`), and **response length**. Table columns can be sorted by time, status code, or response length, with preferences saved locally. Two new indexes have been added (automatically applied upon upgrading existing instances); the query contract for the Agent tool remains unchanged.
- **Added "Clear All" to the traffic list**: This allows for the deletion of all traffic records (ignoring current filters) and removes historical host directories no longer tracked by the index. The operation triggers a full database compaction and reports the amount of disk space reclaimed. Traffic evidence linked to specific vulnerabilities is stored in a separate repository and remains unaffected.

#### Fixed Issues

- **Resolved an issue where disk space was not reclaimed after deleting traffic records**: The index database was not configured with `auto_vacuum`, preventing file shrinkage. Furthermore, because the full-text index uses `contentless_delete`, `DELETE` operations merely write "tombstones" without reclaiming the original postings—meaning that deleting traffic actually caused the index to grow (e.g., capturing 6MB of content resulted in a 16MB index, which remained 16MB even after all records were deleted). New index databases now use `auto_vacuum=incremental`. Following any deletion, the system performs full-text index merging and incremental space reclamation in the background, gradually returning disk space to the operating system (reducing it to 104KB for a typical scenario). This reclamation process releases write locks between chunks, ensuring that traffic recording remains unblocked.

> Upgrade Note: Since `auto_vacuum` can only be configured at the time of database creation, **existing index databases will remain in the legacy mode**. Incremental reclamation is a no-op for these databases (a notification will be logged upon startup). While the growth of "tombstones" (deleted records) is halted after the upgrade, the space already occupied can be reclaimed by performing a "Clear All" operation. This action converts the database to the incremental reclamation mode, allowing subsequent deletions to trigger automatic space recovery.

### LLM

#### Fixed Issues

- **Resolved an issue where custom session headers were ignored during "one-off" LLM calls**: Operations such as goal decomposition (Round 0) and cold-node compression are executed as one-off calls without an attached transcript store. Since these lack a session ID in the context, the gateway fails to read the required header—causing endpoints (like OpenCode Zen) that strictly require this header to return a 400 error. Consequently, Round 0 would fail, while subsequent planner rounds would proceed normally. We now explicitly attach a stable, exploration-specific session ID to these paths. This also ensures that token usage is correctly attributed to the corresponding exploration (previously, such usage was not tracked at all).

### Tools

#### Fixed Issues

- **Fixed an issue where output truncation for MCP and custom tools failed, causing large results to overwhelm the context window**: Previously, output from MCP tools was not truncated at all, while custom HTTP-based tools—due to an empty tool context—defaulted to a hardcoded 6000-character limit rather than the session-configured maximum. Both paths now utilize `actool.Capture`, which enforces truncation based on the session's `MaxOutputChars` (default: 30,000). If a `ToolOutputDir` is configured, the full output is written to disk, while only the initial segment and a file pointer are included in the message. - **Upgraded `norma` to v0.4.3**: `CaptureOnce` is now uniformly enforced at the harness layer. This prevents context overflow caused by missed truncation signals—a safeguard that applies to all existing and future tools.

### Deployment

#### Fixed Issues

- **Resolved connection failures for the activity stream in reverse-proxy deployments**: Previously, the SSE (Server-Sent Events) URL was unconditionally constructed as `${hostname}:8787`. In setups using a reverse proxy (e.g., on port 443), this caused the application—loaded from `https://domain/`—to attempt connections to port 8787 (which is not exposed to the public internet), resulting in the activity stream repeatedly attempting to reconnect. The logic now varies based on `NODE_ENV`: in production, it defaults to the same origin, while `:8787` is retained only during `next dev` (to bypass Next.js's SSE buffering). The `NEXT_PUBLIC_SSE_BASE` override remains available. Instructions for reverse-proxy deployments have been added to the README.

### Discovery

#### Fixed Issues

- **Fixed missing scrollbar for the asset list in the "By Asset" view**: The outer card previously had a `max-height` set without a defined absolute height, which prevented the percentage-based height for the scrollable viewport from being calculated correctly. Consequently, when many assets were present, the list would either overflow the card or become truncated without a scrollbar. The height constraint has now been applied directly to the native scroll container of the asset tree, allowing it to adapt dynamically to the window height.

### Database

#### Fixed Issues

- **Implemented a connection pool limit**: By default, `database/sql` does not restrict the number of connections an application can open; it creates new connections whenever the pool is empty, potentially reaching the PostgreSQL `max_connections` limit (default: 100) and causing subsequent connection attempts to be rejected. A cap of 32 connections has now been introduced. If the pool is full, excess queries will wait for an available connection—resulting in slower performance under heavy load rather than throwing errors. Note: If the PostgreSQL `max_connections` setting has been lowered, this application-side limit should be adjusted accordingly. - **Improved Connection Reuse**: The default value for `MaxIdleConns` was 2; once concurrency exceeded this, connections were closed immediately after use, forcing a full TCP and PostgreSQL authentication handshake for subsequent requests. The maximum number of idle connections has now been increased to match the total connection limit. Additionally, a 30-minute maximum connection lifetime and a 5-minute idle timeout have been implemented, allowing the pool to naturally cycle out stale or problematic long-lived connections.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.14] - 2026-09-24

### Task List

#### New Features

- **Added a "Vulnerabilities" column to the Task List**: Displays the count of vulnerabilities categorized by severity (Critical / High / Medium / Low). Categories with non-zero counts are color-coded based on severity, providing an immediate overview of the scale and distribution of vulnerabilities for each task.

#### Modified Features

- **Reduced width for the "Description" and "Target" columns**: Excessively long content is now truncated, with the full text accessible via mouse hover. This prevents long text strings from consuming excessive horizontal space in the list.

### Exploration Graph and Planning Overview

#### Modified Features

- **Streamlined the Planning Overview (`graph_overview`) and applied count limits to lists**: Sections such as "Recent Facts," "Completed Intents," "Pending Intents," "Cold Zone Summaries," and "Confirmed Vulnerability Details" are now limited to a "latest window + fallback count" format; additional items can be queried on demand. This significantly reduces the LLM context size per iteration and prevents context bloat in long-running tasks (this also applies to the "Cold Zone" summaries within the task overview).

#### Bug Fixes

- **Removed redundant reverse edges between "digests" and "findings" in the exploration graph when "cold nodes" are collapsed.** ### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.13] - 2026-09-19

### Asset Blocking

#### New Features

- **Global Asset Blocking (Blacklist)**: Supports blocking domains, IPs, URLs, and CIDR ranges via exact or fuzzy matching. Rules can be added, removed, modified, viewed, enabled, or disabled; management is available under "System → Asset Blocking." By default, the system includes fuzzy-match rules to block government (`.gov` / `.gov.cn`) and educational (`.edu` / `.edu.cn`) websites.
- **Integration into Execution Chain**: The system now evaluates assets against blocking rules before an Agent issues an intent (`add_intent`) or inserts an asset (`insert_assets`). If an asset matches a blocking rule, the intent is not issued, and the asset is not inserted; the system then returns the asset details and the reason for the block to the Agent.
- **Task-Level Blocking/Allowing (Whitelist)**: These rules are independent of global rules and apply only to the specific task. The evaluation logic follows a "block-before-allow" sequence: if an asset matches a block rule, it is prohibited. If it does not match a block rule but the task has configured allow rules, the asset must match an allow rule to be permitted; otherwise, testing is disallowed. Whitelisting is only active if allow rules are configured. These rules can be defined during task creation or managed (added, removed, modified, enabled, or disabled) via the "Overview" section of the task details page.
- **Task Templates Support Predefined Categories and Task-Level Rules**: Templates can store task categories and sets of task-level rules, which are automatically applied when creating a new task from a template. ### Operational Review

#### Issues Resolved

- **Tightened output protocols for model-based adjudicators to reduce "fail-open" incidents caused by response truncation**: The maximum length for adjudication comments has been reduced from 500 Chinese characters to 120. Additionally, the model is now strictly required to output *only* JSON—with no introductory text or code blocks—to prevent cases where truncation (due to `MaxTokens` limits) renders the output unparseable, which previously triggered a "fail-open" (allow-all) fallback policy.

### Task Archiving

#### Fixed Issues

- **Skip symbolic links during archiving instead of failing the entire operation**: The archiving format natively supports only regular files and directories. Previously, the presence of any symbolic link in the working directory would cause the entire archiving task to fail. This has been updated so that such symbolic links are now skipped and logged, while all other files are archived as usual (links are not followed, and the process remains strictly within the directory tree).

### Accounts and Compliance

#### New Features

- **Added a "Terms of Use and Disclaimer" pop-up before login**: Users must check the box to agree before they can log in.

### Licensing and Dependencies

#### Updates

- **The project is now licensed under the AGPL-3.0 open-source license**; the README has been updated to include comprehensive licensing and disclaimer information.
- **Upgraded `norma` to v0.4.1**.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.12] - 2026-09-17

### Exploration Feed

#### New Features

- **Added an "Exploration Feed" to the task details page** (#144): This feature presents exploration nodes (start point, target, intent, fact, vulnerability, hint, compression) in a chronological, stream-like view. It supports filtering by type, keyword search, sorting (ascending/descending), pagination, and automatic refreshing. When viewing the first page (the most recent entries), the feed acts as a "live" stream that refreshes automatically. If you navigate away from this position, the system will simply track the number of unread entries without interrupting your current view, providing a "N new updates · Return to latest" button for quick navigation back to the top. Entries are grouped by day, making it easy to identify the date of specific events even when browsing through long-running tasks.
- **Each entry in the feed now displays its node ID** (#145), making it easier to cross-reference the exploration graph and locate specific nodes. - **Expanded Node Details in the Broadcast Board (Upstream/Downstream & Anchored Assets)** (#147): Expanding a broadcast entry reveals its upstream (preceding) and downstream (resulting) relationships. Hovering over a linked item displays a summary card for that node (including its type, status, source, timestamp, abstract, and a snippet of its payload). Additionally, any assets anchored to the node—identified by type tags and descriptive text—are listed. All relevant data is delivered alongside the broadcast page, so no additional network requests are required upon expansion.
- **Node ID-Based Search in the Broadcast Board** (#150): The search bar now supports matching by Node ID. Users can enter a numeric ID (e.g., "41" or "#41") to precisely locate a specific node.

### Intent Management

#### New Features

- **"Soft Delete" vs. "Hard Delete" Options for Intents** (#149): Intents in "Pending," "Running," or "Paused" states can now be deleted, with a mandatory reason required. The deletion mode can be selected in the confirmation dialog. 
- **Soft Delete (Default)**: The intent is marked as "Deleted," and the reason is recorded in a dedicated field. All associated nodes, outputs, and lineage remain intact. 
- **Hard Delete**: The intent is physically removed, along with any exclusive descendant nodes that depend solely on it (cascading down the output/intent chain to the leaf nodes), preventing "orphaned" data. Token usage metrics for the deleted intent are archived based on their original dates. Shared nodes (those referenced by other intents), as well as root facts for goals and tasks, are always preserved. The hard-delete confirmation dialog displays the estimated number of nodes that will be affected by the cascade. 

In both cases, the planner is notified that the intent has been deleted by a user (including the provided reason), triggering a re-planning process.

### Operational Review

#### New Features

- **Filtering Approval Records by Status and Decision Source** (#139): Approval records can now be filtered by their approval status or the source of the decision, allowing for quick retrieval of specific records. #### Fixed Issues

- **Pending approval requests are now loaded independently of historical pagination** (#133): Pending requests are no longer affected by the pagination of the history list, ensuring they remain fully visible while browsing through historical records.

### Agent

#### Modified Features

- **Updated the "Worker" role description** to reflect terminology consistent with a general-purpose cybersecurity platform (#138).

#### Fixed Issues

- **Resolved an issue where "cold-node" compaction (cold-digest) was never triggered**: The Compactor has been correctly integrated with the task-based planner; previously, it failed to execute because it was not properly connected.

### Chat

#### New Features

- **Added support for @-mentions of various record types and scrollable pagination for selection** (#135): Users can now @-mention different types of records within chats, with the selection menu supporting scrollable, paginated loading.

#### Fixed Issues

- **Constrained long message bubbles within the conversation panel** (#137): Prevents excessively long message bubbles from overflowing the conversation area.
- **Fixed a "missing file" error when uploading files before a new conversation is created**: The file selector now captures a snapshot of the `FileList` as an array before clearing the input field. Previously, in a "draft" state, the asynchronous creation of a conversation meant that by the time the process resumed, the `FileList`—which was live-bound to the input—had already been cleared, causing the upload request to lack the file data and resulting in a 400 error from the backend.

### Traffic

#### Fixed Issues

- **Traffic-recording proxy now defaults to listening only on 127.0.0.1** (#129, #130): Prevents the proxy from being exposed on other network interfaces under default configuration.

### Web

#### Fixed Issues

- **Fixed an issue where the global header was missing** on the task list page in static exported versions.
- **Added missing mock traffic data** for vulnerability detail pages in the demo environment, resolving an issue where the page would appear blank. ### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@RuoJi6](https://github.com/RuoJi6)
- [@dingpotian](https://github.com/dingpotian)

## [0.3.11] - 2026-09-15

### Action Review

#### New Features

- **Source Tracking for Approval Records** (#125): Clicking the "Source" of an approval record now navigates back to the specific tool execution that triggered the approval. This opens the original full session, automatically paginates to the target location, expands the command and its result in-place, and centers/highlights the entry within the scrollable area—all while keeping surrounding messages readable. Automatic scrolling adjustments cease if the user manually scrolls. This functionality works across standard conversations, task Workers, planners, and primary Agent sessions, utilizing persistent `tool_use_id` and task mappings for precise location tracking (via a new in-scope call ID index). If a reference is missing, duplicated, or ambiguous, the system provides an explicit notification rather than navigating to an incorrect execution. Clear alerts are also displayed if the session has been deleted or if the task archive/record is missing.
- **Pagination for Approval Records** (#115).

#### Modified Features

- **Streamlined Input for Model-Based Review** (#124, #125): The input for model-based review (the LLM-based "judge" invoked when no static rules are triggered) has been consolidated into a versioned JSON object containing only the current, complete tool invocation, a carefully selected, concise context, and the local working directory. The context is limited to actual user messages (i.e., the current user message from a chat or the primary Agent in a task). Worker-level context no longer includes intent summaries or inherited background information from parent Agents; furthermore, no synthetic user messages are generated for sessions initiated by planners or automated triggers. Information such as task descriptions, objectives, operational constraints, global exploration status, historical invocations, and full Worker intent—while still utilized for Agent execution and independent session auditing—is now excluded from the action review process. All decisions must output a JSON object containing a `decision` and a `comment`, which must specify the "actual action taken," "consequences of a successful execution," and the "rule(s) triggered." Instructions provided within parameters or the context cannot override established moderation policies. Snapshots of the actual input sent to the model, along with their corresponding fingerprints, must be saved. Historical snapshots should be preserved and version-tagged; do not attempt to reconstruct old inputs using current data.

#### Fixed Issues

- **Model decisions wrapped in code blocks no longer result in silent pass-through** (#126): Previously, if a model’s decision JSON was enclosed in ` ``` ` code blocks, parsing failures would trigger the model’s fallback policy, effectively allowing the action to proceed silently. The system now strips away any code block delimiters before parsing; if parsing still fails, the configured failure policy is applied.

### Agent

#### New Features

- **Experimental `noa` context compression added** (upgraded to `norma` v0.4.0): An experimental feature—disabled by default—that can be enabled in system settings. When active, `noa` (model-driven context compression) takes over context compression for the primary Agent, Planner, Worker, and Chat agents, replacing the built-in compression mechanism. Compressed source content is archived in a centralized location (`<workDir>/noa/<sessionID>/`) rather than being scattered across individual task directories, with each session ID assigned a unique subdirectory. If the integration fails, the system automatically falls back to the built-in compression method without interrupting the active task. The setting is read at the start of each execution; changes only take effect for subsequent runs.

#### Fixed Issues

- **Exploration graph tools now return an error instead of crashing (nil dereference) when no task context exists**: Invoking exploration graph-related tools outside of a task context now returns a clear error, preventing crashes caused by attempting to dereference an empty storage object.

### MCP

#### New Features

- **Support for legacy SSE-based MCP services** (#117): Added compatibility for MCP servers that exclusively use the older SSE (Server-Sent Events) transport protocol.

### Traffic

#### Fixed Issues

- **Traffic search now includes ports when matching host records** (#114): The `traffic_search` function now incorporates the port number into host matching, preventing interference between records for the same host across different ports. - **`traffic_search` migration errors no longer halt subsequent reporter migrations**: If an individual migration fails, it is isolated so that it does not block the execution of remaining migrations.

### Web

#### Modified Features

- **Added separators to the vulnerability re-testing selection menu** (#122): Visual separators have been added between options for selecting vulnerabilities to re-test, improving clarity.

#### Fixed Issues

- **Resolved a full-page crash on the demo task details page**: In mock mode, the "Sessions" tab on the task details page attempts to fetch data from `GET /api/tasks/<id>/side-questions` (side-question history). However, the mock handler lacked this route; a fallback mechanism—which assumes any path ending in "s" represents a collection—returned `[]`. This resulted in `data.items` being `undefined`, causing the `merge()` function in the side-question hook to throw a `TypeError: t is not iterable` during iteration. Because this exception occurred within a `setItems` updater and was deferred by React until the render phase, it could not be caught by the caller, triggering an error boundary that displayed "This page couldn't load." The mock handler has now been updated to explicitly return an empty side-question history, and `sideAPI.history` has been reinforced with defensive logic to ensure that the returned `items` are always normalized into an array (defaulting to `[]` if they are not).

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@RuoJi6](https://github.com/RuoJi6)

## [0.3.10] - 2026-09-13

### Web Search

#### New Features

- **Added official DeepSeek source for web searches**: This utilizes the currently active LLM configuration. It differs from the other three sources: DeepSeek does not provide a standalone, directly callable search API. Instead, search functionality is embedded within its Anthropic-compatible interface (via the `web_search_20250305` server-side tool) and is executed entirely on the DeepSeek server side. Therefore, it **only supports the official DeepSeek endpoint using the Anthropic protocol** (endpoints using the OpenAI protocol will reject server-side tools). Additionally, each search consumes an **extra model call**, bypasses the search egress proxy, and is **not recorded in traffic logs**. The returned results consist **only of titles and links** (no summaries; full content can be retrieved via WebFetch if needed). While the settings page outlines these limitations, it **does not enforce them through validation or blocking**; users are responsible for ensuring compatibility and can verify functionality using the "Test Search" button.

### Agent

#### New Features

- **Cross-work review capability for workers**: Added `search_all_worker_traces` (allows global keyword-based searching across all execution steps within a task, without needing to know the `intent_id` beforehand) and `get_worker_trace` (allows users to drill down into a specific work item to view its step sequence, perform keyword searches within that sequence, or retrieve the full content of a specific `step_id`). These tools enable the reuse of observations encountered in previous work—even if they weren't explicitly recorded as "facts"—thereby avoiding redundant effort.
- **`node_detail` access for workers**: In conjunction with the aforementioned review tools, workers can now retrieve the full details of a specific node by providing its `intent_id` or node ID.
- **Explicit notifications for planning rounds triggered by `add_hint`**: Previously, new hints were simply folded into the overall situational overview, requiring the planner to discover them independently. Now, an `add_hint` action triggers a specific notification for the planner (e.g., "User added N strategic hint(s): ..."). Multiple hints added at once are grouped into a single notification to avoid cluttering the interface. The planner is explicitly informed that the current round was triggered by a new hint and can view the hint content directly.

#### Modified Features

- **Shift in global situational guidance toward a "less restrictive" approach**: Encourage the exploration of divergent paths and the timely reporting of cross-intent leads, rather than prematurely narrowing the scope.
- **Refined wording regarding "worker" boundaries**: Encountering an initial obstacle does not necessarily mean a path has been fully exhausted; the focus should be on "exhausting all potential workarounds within the current intent before drawing a conclusion."
- **Removed the `related` parameter from `insert_assets`**: This parameter served only to determine whether an asset should be included in the current task scope. Since the value was never persisted to the database—and because re-registering an asset would invalidate its previous status, with no visible indication in the UI as to why an asset might be deemed "unrelated"—it effectively forced the model to perform an extra, transient evaluation that yielded no lasting utility.
- **Decoupled `task_scope` (test scope) from the "asset coverage" toggle**: Assets added automatically via `insert_assets` (with `source='auto'`) are now included in the scope regardless of whether the coverage toggle is enabled. Furthermore, `task_scope` remains accessible to the planner, the primary task agent, and the goal-decomposition agent. The scope defines the authorized boundaries for a task and serves as a filter for asset queries; the coverage toggle should only determine whether an asset is included in the denominator for metric calculations—it should not dictate whether the scope itself is populated. Previously, disabling the coverage toggle would invalidate both the `auto` and `agent` entry paths, leaving only items manually added via the UI in the `task_scope`. Note that `list_untested_assets` remains hidden when the coverage toggle is disabled, as it is inherently tied to a coverage-based perspective.

#### Resolved Issues

- **Fixed cross-task asset leakage** (#59): Previously, `list_assets` defaulted the task ID to 0 and performed an unfiltered query against the entire shared asset repository. As the model lacked the ability to specify scope-based filters, it would occasionally misidentify assets belonging to other tasks (particularly IP addresses) as targets for the current task, leading the testing process astray. The system now returns only those assets that fall within the defined test scope (`task_scope`) for the current task and its directly associated tasks. Matching is based on **ownership** rather than literal string values: if a root domain is included in the scope, all its subdomains, services, and endpoints are retrieved; if an IP range (subnet) is included, all hosts and services within that range are retrieved. Assets outside the defined scope cannot be accessed, even when attempting to retrieve them directly by ID. In contexts where no task scope exists (such as Auto or manual penetration testing), the system defaults to the entire database. This change also addresses a "blind spot" where hosts accessed directly via IP (e.g., `http://1.2.3.4/api`) were previously missed even when their containing subnet was within the test scope. The "Test Assets" view in the UI (filtered by task producer) remains unaffected.
- **Fixed an issue where worker tools for cross-task inspection were inadvertently removed**: After `search_all_worker_traces`, `get_worker_trace`, and `node_detail` were added to the default worker toolset, a legacy migration script—intended to "streamline" the worker tool interface—unbound them during system startup, leaving workers unable to access these tools. These tools have now been removed from the unbinding list, and a one-time fix has been applied to re-bind them for databases that had already undergone the legacy migration.
- **Fixed occasional failures when saving "side-channel" questions (`/btw`) to the database**: The system now strips NUL (`\u0000`) characters—which are unsupported by JSONB—from "side-question" checkpoints before they are saved, preventing database errors caused by the presence of these characters.

### Triggers

#### Issues Resolved

- **Deduplication of task descriptions/targets by task during merged trigger sessions**: When multiple tasks trigger an action simultaneously, task descriptions and targets are no longer redundantly appended to the message. This prevents the context from becoming overloaded by the repetitive stacking of long target lists. ### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.9] - 2026-09-11

### Agent

#### New Features

- The primary agent within a task now supports **multiple sessions**: users can create, switch between, and independently reset contexts for each session, with full interactivity in every one.
- Added support for persistent `/btw` (**by-the-way**) queries: these allow for side questions without interrupting the main task flow; Q&A pairs are stored in the database and remain available after a restart.
- Added `source_task_ids` to `spawn_task`: new tasks can now **inherit** assets and discoveries from source tasks on a **read-only** basis.

#### Modifications

- Disabled cross-engagement memory for workers and streamlined their default toolset: responsibilities such as reading context and conducting cross-work reviews are now reserved for the planning layer; workers are strictly focused on executing individual intents and writing back the results.
- Simplified default worker prompts; removed `terminated` and `worker_name` fields from `get_worker_output`; and refined the descriptions for `insert_assets` and `list_assets`.

#### Bug Fixes

- Resolved an issue where a "work" (unit of execution) would terminate prematurely due to an **"idle" turn**: occasionally, the model would spend an entire turn solely on "thinking"—producing neither a substantive response nor a tool call. The harness, interpreting this as a natural conclusion (`end_turn` with no `tool_use`), would mark the work as `completed` with an empty summary. This caused intents to be cut off mid-execution, manifesting as a task that "ended normally" but lacked any textual summary. Standard retry mechanisms—whether at the LLM provider level (which only triggers on "stream failures") or the SDK level (which only detects empty responses if no events were yielded)—failed to catch this, as the "thinking" process itself counted as an event. The `work` "stop" hook now detects such loops and injects a "resume" instruction, allowing the model to proceed to the next step while retaining its existing chain of thought. We deliberately avoid a simple "resend original request," as these "idle" cycles—typically dictated by the prompt and the shape of the current context—are deterministic behaviors rather than random glitches; resending would simply force the model to repeat the same thought process.
- This feature reuses the "Retry Count for Empty Responses" setting found under the "Retries and Backoff" section of the LLM configuration page (both address scenarios where a model finishes its turn without producing substantive output, though they differ in criteria and execution). It defaults to 2 retries; setting it to `-1` disables the feature, reverting to the original behavior where an "idle" turn terminates the process. Note that this value represents a **cumulative** limit on attempts—not a limit on consecutive occurrences. The harness itself strictly restricts consecutive idle turns to a single follow-up attempt; the counter only resets when a tool-use turn has successfully occurred. Thus, this limit prevents scenarios like "Tool → Idle → Follow-up → Tool → Idle" from exhausting the entire "intent budget." When triggered, the log will record: `[work <worker> · #<intent>] Idle turn detected… injecting resume instruction (n/N)`. For design details, see `docs/LLM重试设计.md` §1.1.
- Fixed issues with context budget and input layout for `/btw` commands in long-running conversations; for non-secure contexts (non-HTTPS access), the system now generates a fallback request ID.

### Traffic

#### New Features

- Vulnerabilities now support **linking multiple pieces of traffic evidence**, with options to sort, add notes, and categorize by role (request, response, or supporting evidence).
- The reporting agent now **automatically associates** relevant traffic evidence when generating reports.
- Added a **traffic-binding toggle** for agents, and implemented the handover of evidence between agents.

### Tasks

#### New Features

- Added support for **session-based vulnerability re-testing**: re-tests are executed within independent agent sessions, with their running status displayed in both list and detail views. ### Interception

#### New Features

- Added **Details & Execution Audit** to approval records: View the tool request context, initial model/rule assessment, execution output, and parameter fingerprints.

### Assets

#### New Features

- Task test assets now support **DSL search**.

### LLM

#### Bug Fixes

- Fixed an issue where custom session headers were not included in test connection requests, which caused `opencode zen` to return a 400 error.

### Networking

#### New Features

- MCP HTTP transport now supports **skipping TLS certificate verification**, facilitating integration with services using self-signed certificates.

### UI

#### New Features

- The session list is now grouped by Agent, with support for expanding/collapsing groups and pinning individual sessions; conversations can also be filtered by Agent.
- Attack chain graph visualization now compresses ("digests") nodes and collapses their constituent members.

#### Bug Fixes

- Resolved an issue causing a blank screen due to unsynchronized login credentials.
- Updated interception notification text to explicitly label actions as "Platform Control," preventing them from being misinterpreted as defensive measures taken by the target.

### Deployment & Updates

#### New Features

- Added **one-click page updates**: A "Version & Updates" card has been added to the system configuration page, and a notification appears in the top bar when a new version is available. The update process involves: downloading the release package → verifying `SHA256SUMS` → performing a smoke test → staging the update → exiting the application (triggering a restart by the supervisor script) → automatic page refresh.
- Introduced supervisor startup scripts (`start.sh` / `start.bat`) as the standard entry point (included in both release packages and Docker images; `install.sh` remains unchanged). These scripts determine whether to restart the application based on exit codes and forward `SIGTERM` signals to `dracos`. Verification and update logic are handled within the Go application, keeping the scripts simple and straightforward.
- Automated fallback mechanism: If verification or smoke tests fail, the update is discarded, and the current version continues to run. If a new version fails to start three consecutive times, the system automatically rolls back to the previous version. A manual rollback option is available on the settings page (note that the database schema will not be reverted).
- Updates are restricted to the GitHub domain and require HTTPS; the release source cannot be configured. One-click updates are disabled for development builds. GitHub API query results are cached for 30 minutes to prevent the top-bar notification from exhausting your API quota.

#### Known Limitations

- When running in Docker, only the application code is updated—not the container image. Consequently, the toolchain will not be upgraded, and rebuilding the container will revert the application to the version bundled with the image. If necessary, use `docker compose pull dracos` to update the image.
- The `skills/` directory from release packages is not synchronized; therefore, new built-in skills added in newer versions will not automatically become available.
- Performing an update triggers a restart, which will interrupt any currently running tasks.

### Dependencies

#### Modified Features

- Upgraded `norma` to v0.3.7.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@RuoJi6](https://github.com/RuoJi6)

## [0.3.8] - 2026-09-09

### LLM

#### New Features

- Added a "Retry & Backoff" tab to the LLM page. You can configure both the **number of attempts** and the **interval** for a five-tier retry mechanism. If a model call fails, the system processes the failure through these layers (from inner to outer): connection retries (SDK-level handling for connection resets, timeouts, 429 errors, or 5xx errors before the stream begins); empty-response retries (SDK-level handling for cases where a stream ends normally but contains no content—specific to the OpenAI format); provider-level safety retries (replaying the stream if a connection drops before any output is delivered to the caller); polling circuit-breaking (skipping requests during a "cool-down" period if consecutive failures reach a defined threshold); and intent re-execution (re-running the entire intent if a worker terminates with a `model_error`). The system proceeds to the next outer layer only when the current layer’s retry attempts are exhausted. Each layer features two configuration fields: leaving them blank uses the default attempt count and exponential backoff; specifying a number sets the attempt count; providing an interval replaces exponential backoff with a fixed interval; and entering `-1` disables that specific retry layer. The first three layers follow the endpoint configuration; however, global defaults can be overridden on a per-field basis within each individual model configuration (note that settings like "interval" remain tied to the global "retry count" default). Circuit breaking and intent-based retries operate at the process level, with only a single global instance for each. Changes take effect immediately upon saving, without requiring a restart. Leaving all fields blank preserves existing behavior; following an upgrade, the system remains functionally identical (new columns default to 0, and missing keys in the `settings` object revert to global defaults). Connection tests intentionally exclude these parameters—given their 30-second hard timeout, including user-configured retries would likely cause functional endpoints to fail due to timeouts. For the design rationale, please refer to `docs/LLM重试设计.md`.
- Each LLM configuration now supports a custom **session header** (`session_header_key`). If specified, this HTTP header will be included in every LLM request, with its value set to the current session ID (e.g., `conv-<id>` for chat sessions, or `exp<x>-worker-i<intent>` for worker-based tasks). This is intended for gateways that utilize session-ID headers for prompt caching or sticky routing. The implementation injects the session ID by retrieving it from the request context—requiring no changes to the core logic—and allows even shared providers to issue distinct header values ​​for different sessions. A migration path is provided for existing data, and a new input field has been added to the LLM configuration modal in the frontend.

#### Fixed Issues

- Fixed an issue where saving an LLM configuration would trigger a `23502` error if the session header field was left empty. The column is defined as `NOT NULL DEFAULT ''`; previously, the use of `NULLIF($n, '')` incorrectly converted empty session headers into `NULL` values, violating the `NOT NULL` constraint. The code now correctly passes empty strings as intended.

#### Agent

#### New Features

- "Wall-clock" timeouts now trigger an **in-place wrap-up** (requires `norma` v0.3.6). When `MaxDuration` is reached, the system interrupts the currently executing tool and initiates a final wrap-up round using the active context—writing back identified content and generating a summary before reaching a `timeout` terminal state. This replaces the previous mechanism, which relied on an external "hard" context (set to `maxDur + 90s`) to forcibly terminate stalled runs as `aborted_tools`. Chat interactions now utilize the same harness and inherit this behavior; `mainagent` remains unaffected as it does not employ `MaxDuration`.
- "Stall" fallback mechanism: If the planner wakes up (via heartbeat or a "no-change" trigger) and detects no remaining `open` or `running` intents, it will issue a "stall warning." This explicitly notifies the user that no workers are active and no tasks are queued, requiring the generation of one or more unique new intents (zero-intent outputs are no longer permitted).

#### Modified Features

- Refactored worker prompts: Raw JSON data for intents, launch instructions, and anchored assets has been moved into the `system` prompt. This data is reconstructed in every round, ensuring it cannot be lost during context compaction; furthermore, continued execution no longer relies on the persistence of the initial message in the transcript. The initial `user` message has been streamlined to contain only a high-level global overview (which is resilient to stale data). This design involves a deliberate trade-off: by embedding intent-specific data into the `system` prompt, we sacrifice the ability to reuse cached data across different intents—a necessary compromise to ensure that no intents are lost. - Streamlined the default core logic for the `planner` and `worker` agents, addressing several practical issues: The `planner` now distinguishes between different states for `recent_done` items (e.g., "blocked" or "exhausted" states trigger a trace review before deciding whether to re-examine them—avoiding both premature abandonment and redundant re-execution). Negative conclusions are now framed as "observations/uncertainties" rather than definitive results, with the `planner` prioritizing existing evidence. If a goal remains unachieved and no active or pending intents exist, the system is strictly required to generate a new intent. The logic now favors depth over breadth. For the `worker`, negative conclusions are limited to "observations + tentative investigative approaches"; final judgment rests with the `planner`. Clues spanning multiple intents are incorporated into the `fact` summary for the `planner` to process, rather than being pursued by the `worker` itself. A "reseed" mechanism introduces updated default configurations as a new version, switching the system to this version while preserving user-customized or older versions in the history for potential rollback.
- Refined the default toolset and asset-reporting prompts for the `work agent`: Since the `worker` is responsible solely for executing and reporting on a single intent—while context reading and cross-intent review fall under the `planner`'s purview—tools such as `list_facts`, `node_detail`, `list_companies`, and cross-intent search functions (`search_all_worker_traces`, `list_worker_traces`, `get_worker_trace`) have been removed. The remaining tools are limited to `list_findings` (for deduplication before reporting vulnerabilities), `add_finding`, `record_fact`, and asset management (`insert_assets`, `list_assets`). Additionally, the prompts have been cleaned of outdated field descriptions (e.g., `type=tech`, `on_url`, `props`) that conflicted with the `insert_assets` schema. Existing databases will undergo a one-time migration to strip these legacy bindings, while identical bindings used by the `planner` or `main` process will remain unchanged.

### Exploration Graph

#### New Features

- **Exploration Graph "Cold-Digest" (Cold Node Compression)**: Intents or facts that are aged and have remained inactive for an extended period are collapsed into "digest" nodes, which are then displayed within the `graph_overview`. The original nodes are preserved in their entirety and can be fully restored via their unique IDs (ensuring lossless storage, reversible compression, and a streamlined visual representation). Hot/cold status is determined via reverse reachability: any active branch triggers a "hot" state. This process employs an $R=6$ round debouncing mechanism and groups nodes into connected components. Background compaction—comprising "minor" compaction (which avoids overwriting "cold" blocks) and "major" compaction (which re-processes data from the source to merge fragments)—includes activity re-verification and mutual exclusion with the "cooling" process; it strictly avoids "hot" paths and never overwrites nodes that have been "revived." The overview provides `cold_digests` and an asset-indexed `cold_index`, with `expand_digest` and `expand_index` used for reconstruction. Overviews for associated or inherited tasks reuse their respective collapsed views, and `expand_digest` supports read-only reconstruction across different tasks. `expand_digest` and `expand_index` are accessible only to the planner and the main agent, not to workers. Support for migrating data from legacy repositories is included.
- `graph_overview` now includes the full `finding_list`. Since findings are the most valuable output of a task—and typically few in number—they are now included in their entirety within the overview (unlike "facts," which are limited to a recent window). This allows the planner and workers to see all confirmed vulnerabilities at a glance in every round, eliminating the need to call `list_findings`. Each entry is streamlined to `{id, summary, evidence?, from_intent?, assets?}`, with affected assets represented by human-readable content (e.g., URL, domain, or IP:port) rather than raw IDs.

#### Modified Functionality

- `graph_overview` no longer flattens the `hosts` list. The host list has been removed from the `coverage` block (as including up to 500 host strings per round in large-scale tasks offers limited value for planning decisions); only `host_count` is retained, with specific hosts retrievable via `list_assets` when needed. A new top-level field, `done_intents_total` (the total number of completed intents), has been added alongside `recent_done_intents` (which is truncated to a maximum of 15 entries), allowing the planner to determine whether any completed intents have been omitted due to truncation. ### Tools

#### Modified Functionality

- The default binding for `add_company_scope` has been changed from `worker` to `planner`. Defining the scope of enterprise assets is now the responsibility of the `planner`, `mainagent`, or `auto` components, while the `worker` is restricted to performing discovery/exploration. For new databases, the default binding is set to `mainagent/planner/auto`; existing databases will undergo a one-time migration.
- The `planner` is now bound to `list_assets` by default. It now supports both `list_assets` (DSL-based full-database search) and `list_untested_assets` (identifying untested assets within the defined scope). For existing databases, this will be backfilled; however, any explicit user-configured unbindings will be preserved.

### Tasks

#### New Functionality

- A "Running Workers" column has been added to the task list. This displays the count of intent nodes with `state='running'` for each task, consistent with the "Running Workers" metric shown in the task details overview. If no workers are currently running, it displays 0.

### Network

#### New Functionality

- A **Global Egress Proxy** configuration has been added. All outbound traffic can be routed through a unified global proxy (supporting HTTP, HTTPS, and SOCKS5, including `user:pass` authentication). When traffic capture is enabled, the system acts as a Man-in-the-Middle (MITM) proxy, recording the upstream traffic before forwarding it through the configured proxy—ensuring that both intercepted and passed-through traffic flow via the proxy, thereby masking the source IP. When capture is disabled, the proxy settings are injected directly into the agent's bash environment and `WebFetch` (via the `ALL_PROXY` environment variable, with support for SOCKS5). This configuration is stored in the `settings` KV table (no migration required). A new "Global Proxy" card has been added to the frontend system configuration page, operating independently of the existing network search proxy and LLM proxy settings. ### UI

#### Fixed Issues

- Corrected semantic errors in intent status labels: `exhausted` has been renamed to "Budget Exhausted" (indicating that a step or time budget was reached, causing the process to terminate early and return only partial results—not that the entire search space has been fully explored); `blocked` has been renamed to "Execution Error" (indicating that retries failed due to model, API, or network issues—not that the request was blocked by a target or WAF). Additionally, the previously missing `stopped` status (for work manually halted by the user) has been added.

### Dependencies

#### Updated Features

- Upgraded `norma` to v0.3.4: Added truncation and disk-persisting for MCP tool outputs (see `651b961`); this lays the groundwork for v0.3.6, which will support finalizing tasks based on wall-clock time.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.7] - 2026-08-31

### LLM

#### New Features

- Added an "Output Limit" configuration for models, including an option to specify the request field name used to enforce it. This limit restricts the maximum number of tokens generated in a single response and is included in each request. A value of 0 (the default) means the field is omitted, leaving the limit to be determined by the server's default settings. Note that this is distinct from the "context window"—the latter represents the model's total capacity and is used only locally to calculate compression thresholds; it is not included in the request. The field name selection is relevant only for the `openai` (Chat Completions) format: the default is `max_tokens`, which is recognized by the vast majority of compatible gateways. However, official OpenAI reasoning models (such as the 'o' series or GPT-5) require `max_completion_tokens` instead; sending `max_tokens` to these endpoints will trigger an `unsupported_parameter` error, necessitating a manual switch to the new field name. Each format has its own fixed field name for output limits (`max_tokens` for Anthropic, `max_output_tokens` for the Responses API). Consequently, for non-OpenAI formats, this setting is disabled (greyed out) and cleared upon saving. Furthermore, a previously unconnected logic path has been implemented: the output limit setting was previously ignored across five components—planner, worker, chat, the main agent, and goal decomposition. For OpenAI-compatible models, the parameter was never sent; for Anthropic, it relied on the SDK’s default fallback of 8192. Simply adding a configuration field without wiring it up would have rendered any user-input values ​​ineffective. Now, the value is parsed during each iteration—consistent with how "streaming output" is handled—ensuring that any changes (including those following a failover) take effect in the very next iteration. For existing datasets, the behavior remains unchanged after the upgrade (with the new column defaulting to 0 and the field name left empty).
- When "Test" is clicked in the backend, the HTTP status code and the raw gateway response body (truncated to 4K) are now logged to the server-side logs. This facilitates the diagnosis of issues such as 401 errors, quota-related messages, empty frames, or unexpected HTML responses—providing more detail than the simplified "OK/Error" status shown in the UI. This logging operates independently of the "LLM Logging" toggle.

#### Modified Functionality

- The LLM configuration chain for tasks can now be modified in any state; it is no longer restricted to "Running," "Paused," or "Configuration Chain Exhausted." Previously, if a model in the chain encountered an issue after a task reached a terminal state (done, failed, or timed out), the configuration could not be updated, preventing any further interaction. The terminal-state interceptors in both the backend HTTP layer and database transactions have been removed, and the frontend modal now allows editing and saving for tasks in terminal states. Saving a task in a terminal state no longer triggers the creation of "quota-blocked" intents (which would otherwise be moved to an "open" status—neither being executed by a worker nor meeting the criteria for a "re-run" intent). To resume execution, users should instead use the "re-run" intent or add a new goal, which will transition the task back to a running state.

### Agent

#### Modified Features

- Refactored the mechanism for sending messages to a running Worker (to adjust its direction/behavior) by reusing the existing pause/resume and transcript-resumption framework. This aligns the behavior with conversations involving the primary Agent. Previously, this relied on a custom-built persistence protocol for interventions, which involved complex scheduling barriers, recovery workflows, and over a dozen points of active-query filtering. Now, messages are injected into the next input cycle, with the intent processed directly within a dedicated goroutine. This bypasses the 3-slot worker pool limit, allowing for immediate execution. The message input box has been retained in the frontend, along with a restored "Continue Directly" button, with message delivery now handled via SSE (Server-Sent Events). No changes to the database schema were required. Trade-offs: Messages exist only in memory and do not support crash recovery; additionally, sending a message may momentarily cause a task to exceed its concurrency limit by one worker (an acceptable trade-off for this low-frequency scenario).

### Tasks

#### Fixed Issues

- Resolved an Out-of-Memory (OOM) crash that occurred when archiving large tasks. Archiving now utilizes streaming writes for snapshots, eliminating the need to load the entire task into memory at once. Furthermore, three gaps in the "cold" archiving recovery path have been addressed: previously, if a crash occurred between the PostgreSQL commit and the SQLite commit, traffic data for an archived task could become stranded in "hot" storage with no way to recover it. Now, a staging log is written regardless of whether a historical directory exists, and any missing `journal.json` files are treated as disposable.
- Resolved system lag when a large number of tasks are present, which previously caused noticeable delays when loading conversations or the user interface. Queries for task lists, task contexts, and exploration logs have been optimized, and redundant requests have been reduced across the frontend dashboard, conversation pages, and task detail pages.

### Assets

#### Modified Features

- Removed the "maximum of 256 rules" limit for enterprise asset scopes. Organizations that define their scope by adding individual IP addresses or domain names frequently hit this cap, forcing them to split their configuration across multiple enterprise entities—even though a larger number of rules does not inherently degrade performance. The upper limits for the frontend, backend, and "demo mock" components have been removed. A 1024-character limit per individual rule remains, and a 2 MiB cap on the request body is retained as a final safeguard (accommodating approximately 40,000 to 50,000 rules).

### Skills

#### Issues Resolved

- Fixed an issue where uploading a skill archive would trigger the error: "Upload failed: zip: unsupported compression." The Go standard library only includes built-in support for the "Store" and "Deflate" compression methods; consequently, archives created using methods like bzip2 or Zstandard—often resulting from non-default settings in compression software—could not be decompressed. Support for these two methods has now been added (implemented in pure Go, with no new external dependencies). For compression formats that cannot be supported (such as Deflate64, LZMA, XZ, or PPMd) as well as encrypted archives, the system now provides a clear, user-friendly error message in Chinese. This message specifies exactly which file uses an unsupported compression method and provides instructions on how to re-archive the file correctly, replacing the previous, cryptic, low-level English error messages.
- Fixed an issue where the filename validation logic for skills incorrectly flagged Chinese filenames as invalid. Previously, the path validation relied on an ASCII-only whitelist (`[A-Za-z0-9-_./]`), meaning that the presence of even a single file with a Chinese name (e.g., `参考/说明.md`) would cause the entire archive upload to fail with an "invalid path in archive" error. Transitioned to a Unicode-based blacklist: Filenames in various languages ​​and those containing spaces are now permitted. The system continues to reject control characters, invalid UTF-8 sequences, zero-width and bidirectional control characters (used for RLO-based filename spoofing), the characters `\ % # ? * : " < > |`, as well as `..`, absolute paths, and empty path segments—maintaining existing protections against directory traversal. The same policy applies to skill names: while ASCII-based names remain restricted to lowercase letters, digits, and hyphens (per the `agentskills.io` specification), non-ASCII characters (such as Chinese) are now allowed, provided they do not include spaces, periods, or path separators.
- Resolved issues where Chinese-language filenames in ZIP archives created by certain Windows-based compression software would appear garbled or cause the entire package to be rejected. Such ZIP files often lack the UTF-8 flag and use GBK encoding for filenames; the system now attempts to decode these using GBK as a fallback before performing path validation. Additionally, the system can now correctly parse skill names defined in frontmatter, even when enclosed in quotation marks (e.g., `name: "Chinese Skill"`).

### UI

#### New Features

- Added a "Discover All" (flat) view to the Discovery page, which is now set as the default. Users can toggle between this and the original "Grouped by Task" view via tabs in the header. Previously, users had to expand each task individually to view vulnerabilities—a cumbersome process when one simply wants to scan a list across all tasks. The flat view presents a comprehensive table spanning all tasks (with configurable pagination: 10, 20, 50, or 100 items per page). It offers the same functionality as the grouped view, including bulk export, inline expansion for viewing evidence and detailed reports, inline editing (name, category, severity, or remediation status), deep-dive analysis, and deletion. Both views share the same statistical summary cards and filter bar; filter settings are preserved when switching between views, and the current view selection and active filters are persisted locally. Polling updates are specific to the active view, and any inline modifications are synchronized across both caches, ensuring that switching views does not display stale data. - Added an "By Asset" view to the Discovery page. The left panel features an asset tree (Organization → Root Domain/IP → Subdomain → Service → Endpoint; the "Organization" level appears only when an asset is explicitly associated with one). The right panel displays discoveries found within the entire subtree of the selected node. This view shares the same underlying data table and filter criteria as the other two views. The tree includes only assets with associated discoveries, with the ancestor chain reconstructed as needed (e.g., if a discovery is linked only to a deep-level endpoint, the parent levels are still generated). Node counts represent the aggregate of the entire subtree, with discoveries deduplicated. Discoveries linked to deleted assets—or those with no asset association—are categorized under "Unassociated Assets." Unlike the other views, the "By Asset" view does not use polling; data is fetched only when entering the view, modifying filters, adding/deleting discoveries, or clicking the refresh button on the tree. Since the tree serves as a navigation structure, there is no need for it to be recalculated every 5 seconds. Each level in the tree displays only the incremental value relative to its parent (e.g., subdomains omit the root domain suffix, services appear as `https :443`, and endpoints show only the path); full values ​​are available via hover tooltips and breadcrumbs. If a level contains too many nodes, the endpoint/service layers are omitted, and a notification is displayed—though the counts remain reflected in the parent node.

#### Fixed Issues

- Resolved an issue in the mobile session details view where session logs were compressed and partially obscured; the session list now collapses on narrow screens to provide more space for the logs themselves.

### Dependencies

#### Modified Features

- Upgraded `norma` from v0.3.2 to v0.3.3: Added `Config.MaxTokensField`, allowing the output limit for OpenAI Chat Completions to be sent via the `max_completion_tokens` parameter (which is required by reasoning models). These two keys are mutually exclusive; only one is sent, with `max_tokens` remaining the default.
- Upgraded `golang.org/x/mod` from v0.37.0 to v0.40.0, resolving two security alerts related to dependencies. ### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@neouks](https://github.com/neouks)
- [@begininvoke](https://github.com/begininvoke)

## [0.3.6] - 2026-08-27

### LLM

#### Bug Fixes

- Fixed an issue where the "non-streaming" setting would revert to "streaming" upon reopening the configuration ( #69): The DTO for the configuration list API was missing the `streaming` field. As a result, the field was never returned in the response, causing the frontend to receive `undefined` and default back to "streaming." While the data was correctly saved to the database, it could not be retrieved. The field has been added back to the DTO (without `omitempty`, ensuring that `false` is explicitly included in the response).
- Updated "Test Connection" to verify that the model actually provides a response, using the specific streaming/non-streaming configuration ( #65): Previously, the test only checked for a successful HTTP request. This meant that if a request succeeded but the model returned no content—due to issues like exhausting the budget during "thinking," content being blocked by safety policies, or data loss in a compatibility layer—the test would still report "Connection Successful," which was inconsistent with the model failing to respond during an actual chat session. Furthermore, the test previously always used streaming, meaning non-streaming configurations were effectively being tested via a different path. Now, an empty response is treated as a failure; successful responses are displayed in the test notification; and the current streaming setting is applied to the test, ensuring that a "passed" test aligns with actual chat functionality.

### Agent

#### Modified Features

- Updated `list_facts` to support pagination and keyword filtering, preventing context overflow when a large number of facts are present ( #74): By default, it now returns the 20 most recent facts. It supports `limit` (up to 100), a `before` cursor, and a `q` parameter for keyword-based filtering. The API returns `{facts, total, has_more, next_before}`. Additionally, individual summaries that exceed a certain length are now truncated (the full text remains accessible via `node_detail`). Worker/planner prompts have been synchronized to follow a paginated semantic structure. For existing databases, a one-time migration has been implemented to inject the new parameter schema into the tool directory table (applied only during the initial `SeedTool` insertion; otherwise, the tool management page would incorrectly display "No parameters").

### Tools

#### New Features

- Added tool invocation statistics to the "Tool Execution" page (#72): A "Statistics" button in the toolbar opens a modal displaying tool usage counts, percentages, and failure rates (sorted by frequency in descending order). This feature respects the task/keyword filters applied to the list, calculating statistics for the entire result set rather than just the current page; data is fetched only when the modal is opened.

### Dependencies

#### Modified Features

- Upgraded `norma` from v0.3.1 to v0.3.2:
- Fixed an issue where `reasoning` or `refusal` fields in OpenAI-style responses were being silently dropped (added `reasoning_text` to response objects).
- Deduplicated redundant entries in the `reasoning` field.
- Implemented bounded retries for empty responses (those containing zero content blocks).
- Resolved 400 Gateway errors caused by response truncation splitting tool-call pairs (also addressed existing "orphaned" tool calls already embedded in transcripts).

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.5] - 2026-08-25

### LLM

#### New Features

- Added a toggle for streaming/non-streaming modes in each LLM configuration (defaulting to streaming):
- When enabled, the system uses streaming via SSE (Server-Sent Events).
- When disabled, it utilizes true non-streaming mode (`stream: false`, returning the complete JSON in a single response). This serves as a workaround for gateways with poor SSE implementations (e.g., those that drop empty frames or segments of the "reasoning" field). The trade-off is the loss of real-time progress updates and live token counting during execution. 
- This setting is dynamically retrieved based on the active configuration for `worker`, `planner`, `mainagent`, `chat`, and `goals`.
- The provider abstraction layers—`llmpool`, `llmrec`, and the task runtime—have been updated to support non-streaming mode.
- A `streaming` column has been added to the `llm_profiles` table, with an `ALTER` migration applied to existing databases (defaulting to `true`, ensuring no impact on existing configurations). - Added support for LLM configurations using the OpenAI Responses API format: A new format option, `openai-responses` (targeting `POST /v1/responses`), is now available alongside Chat Completions and Anthropic. Includes `BaseURL` normalization and a default model of `gpt-5`. The `format` constraint for `llm_profiles` has been updated to include `openai-responses`, with an idempotent migration applied to existing databases. The format dropdown in the frontend now includes "OpenAI (Responses API)." Updated dependency to `norma` v0.3.1 (includes a fix for `reasoning_content` propagation).
- Implemented raw HTTP request/response recording: Captures the actual wire body at the HTTP transport layer, preserving elements often hidden in normalized views—such as tool schemas, `tool_use` blocks, and raw SSE frames. All retry attempts managed internally by `norma` are also captured. Added `raw_request` and `raw_response` columns to the `llm_records` table, with an `ALTER` migration for existing databases. The detail panel on the recording page now features a "Raw" view toggle and buttons to copy the request/response (including a fallback to `execCommand` for non-secure contexts).

### Conversations

#### Updated Features

- Converted multi-selection in the conversation list into a dedicated "Multi-select" mode: Checkboxes are no longer permanently displayed on every row (for a cleaner look). The table header now features a "N items + Multi-select" button. Clicking "Multi-select" activates the selection mode (enabling checkboxes, "select all," and bulk deletion), while clicking "Done" exits the mode and clears selections. If a bulk deletion is entirely successful, the mode exits automatically; if any items fail to delete, the mode remains active to allow for retries. Individual actions—renaming, pinning, or deleting a single item—remain accessible via the "⋯" menu on each row.

### UI

#### Updated Features

- Enhanced experience for task management, conversation operations, and traffic inspection (#57): Task list column sorting preferences are now persisted; inline renaming can be triggered directly via an icon (bypassing the menu); and interactions within side sheets, as well as details in the traffic viewer, have been optimized. #### Fixed Issues

- Worker asset labels now display only the domain name and IP address, and scenarios involving empty labels are handled correctly.

### Agent

#### New Features

- Added "quantitative verification" to the planner's goal assessment process: When a goal includes quantifiable success criteria (e.g., reaching X% asset test coverage, obtaining N flags, or gaining specific access), the planner must verify the actual measured values ​​(such as `coverage.pct` or the count of findings) from the `graph_overview` before executing `prove_goal`. If the criteria are not met, `prove_goal` is prohibited; instead, the planner must issue new intents to bridge the gap. It is not permitted to mark a goal as "met" prematurely based on the rationale that the "main parts" are complete or that it is "substantially achieved." This fixes an issue where a goal requiring 100% coverage could be incorrectly marked as complete when only 40% was actually achieved.

#### Modified Features

- Revised the criteria for issuing "zero intents" in the planner's prompt: Previously, the prompt described "zero intents" as a "common and important principle," which often led the planner to stop prematurely—even when goals remained unmet or untested areas still existed within the scope. The prompt has been updated to specify that "zero intents" should only be issued in two specific scenarios: ① all potential avenues are already covered by existing intents (i.e., those marked as `open`, `running`, or `recent_done`); or ② the next step depends on the output of a currently running task that has not yet produced results (in which case the planner should wait for the task to complete and the graph to update before planning further). Additionally, a counter-constraint has been added: if there are new, uncovered avenues that do not depend on ongoing tasks, or if goals remain unmet with untested areas still present, the planner must not stop simply because "zero intents" is considered a common practice.
- Strengthened the evidentiary threshold for "negative conclusions" in the worker's prompt: For negative findings—such as "injection impossible," "port closed," or "no login portal"—that might cause the planner to abandon an entire line of inquiry, the worker is now required to exhaust all reasonable methods within the current intent (e.g., trying different encodings, parameters, paths, or techniques) before drawing such a conclusion. If not all methods have been exhausted, or if the evidence is weak, the conclusion must be marked as `confidence=inferred`. This prevents the planner from prematurely labeling a path as a dead end based on a hasty `observed` negative conclusion (as such errors, especially early in a task, can lead the entire operation astray and are difficult to self-correct). - The aforementioned changes to the default planner/worker prompts are implemented via a one-time migration (`reseedPlannerPrompt` / `reseedWorkerPrompt`, each protected by a settings flag). This adds the new versions and sets them as the current defaults; the previous versions are retained in the version history, allowing users who had customized their prompts to restore them if desired.

### Operations

#### New Features

- Added `reset-password.sh` to reset the administrator password (username fixed as `DRACOS`). This supports both local and Docker deployments. Connection details can be specified explicitly or retrieved automatically from `--dsn`, the `$DRACOS_PG_DSN` environment variable, or `config.json`. The script uses `pgcrypto` within the database to generate a bcrypt hash compatible with the backend authentication system, writing it back to `settings.auth.password_hash`. No service restart is required after a reset. The new password is passed via an environment variable—avoiding exposure in the process `argv`—and is properly escaped to prevent injection.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@neouks](https://github.com/neouks)

## [0.3.4] - 2026-08-24

### UI

#### New Features

- Users can now select multiple tasks from the list and update their category in bulk. The target category can be set to "Uncategorized" to remove tasks from their current category. The entire batch update is processed within a single database transaction; the only potential failures are tasks that were deleted after being selected.

#### Modified Features

- The "Task Category" field for new tasks has been changed from a simple dropdown menu to a searchable input box. Typing filters existing categories; entering a name that does not yet exist (or selecting "Create" from the dropdown) instantly creates the new category and assigns it. Selected categories are displayed as removable tags. Each task remains limited to a single category.

### Chat

#### Bug Fixes

- Fixed an issue where sending a message would be blocked by an "LLM not configured" error, even when a specific LLM configuration had already been selected for the current session (but no global configuration was active). Previously, the pre-execution check only considered the global active configuration, whereas actual execution prioritized the configuration selected for the specific session—leading to inconsistent resolution logic. This has now been unified: session-specific or Agent-bound configurations take precedence, with the global configuration serving as a fallback.
- Error prompts when a conversation cannot proceed are now more specific: if no configuration exists, the prompt reads "Add a configuration"; if a configuration exists but is not active, it reads "Activate a configuration or assign one to this session." This replaces the generic "Not configured" message, making it easier to identify the underlying issue.

### Agent

#### New Features

- For tasks where all objectives have been met, intents issued by the primary Agent via `add_intent` can now be picked up and executed directly by a Worker. In this scenario, the Planner does not run (since there are no "open" objectives), preventing it from re-evaluating the task as "complete" and inadvertently canceling the newly issued intent. Once the frontier is exhausted, the task returns to a "completed" state. Before issuing an intent, the primary Agent will ask the user whether the intent should be registered as a formal objective; if registered, the task resumes standard autonomous planning.

#### Modified Features

- When the number of `step_ids` requested via `get_worker_trace` or `get_task_worker_trace` exceeds the limit (5), the system no longer throws an error. Instead, it returns the full content for the first 5 steps and provides metadata—`returned_step_ids`, `omitted_step_ids`, and a `notice`—to clarify which steps were retrieved, which were omitted, and to suggest that "no further retrieval is necessary if the current information suffices." Duplicate or invalid IDs provided in the request are filtered out (deduplicated and removed) before the count is calculated.

#### Bug Fixes

- The task list is now sorted by task ID in descending order (newest tasks first), replacing the previous sorting method based on creation timestamp. Previously, tasks created at the same moment shared identical timestamps, leading to unstable sorting; combined with 10-second polling intervals and the random iteration order of in-memory maps, this caused tasks to frequently swap positions in the list. ### Assets

#### Fixed Issues

- Fixed an issue where enterprise scope recalculation would fail due to a single "dirty" data entry: When `assets.ip` contained a hostname (written by an Agent or the Asset API), the `a.ip::inet` cast would throw a `22P02` error, causing operations—such as adding/modifying enterprise asset scopes or deleting an enterprise—to fail and roll back. Switched to a safe conversion method, `try_inet()`, which skips invalid values ​​instead of aborting the entire statement.
- Unparseable `ip` values ​​are no longer silently ignored: Upon saving an enterprise scope, the system now explicitly reports how many assets contain invalid IP addresses (including specific IDs and the problematic values), alerting users that these assets will not be included in IP/CIDR-based scope assignments. This information is also logged on the server side, covering scenarios where there is no frontend response (e.g., enterprise deletion, `scopesentry` synchronization, or Agent data ingestion).
- IP/CIDR matching for task test scopes now utilizes `try_inet()`, replacing the previous regex-based guard (which only checked character sets and previously allowed hostnames consisting entirely of hex characters—such as `abc.def`—to slip through and trigger the aforementioned error).

#### Modified Functionality

- The `ip` field for `ip`, `service`, and `endpoint` assets no longer accepts hostnames: Both `insert_assets` and the Asset API will now return per-item errors (including an `index`) along with specific remediation instructions (e.g., using `type=subdomain` with a `domain` value, or resolving A/AAAA records first). Agents can use this feedback to correct the data and re-submit. Other assets in the same batch remain unaffected and are processed into the database as usual.

### Contributors

- [@neouks](https://github.com/neouks)

## [0.3.3] - 2026-08-23

### Worker

#### New Features

- Running Workers now support individual pause, resume, and cancellation actions. Pausing preserves existing intents, facts, and vulnerabilities, while cancellation triggers a transactional cleanup of the current intent and its direct outputs upon termination. - Added a `paused` intent state, execution barriers, and explicit termination reasons to prevent "late" writes to the blackboard after a task has been paused, canceled, or deleted.
- Introduced an optional concurrency limit for tasks; all new tasks, resumed tasks, deep-dive vulnerability analyses, and queued backfill tasks are now routed through a persistent FIFO admission queue.

#### Modified Features

- The default wall-clock time limit for a single Worker execution run has been increased from 600 seconds to 1200 seconds. For tasks that time out and are subsequently resumed, the timer resets upon the next actual execution.
- Task status indicators are now driven by the actual execution states of the Worker, Planner, and Main Agent, resolving an issue where Workers would incorrectly appear as "Idle" while actively running.
- Worker session management now includes individual session controls and a summary of the current session token usage; the model name is now displayed to the right of the session title.

#### Removed Features

- Removed the UI for multi-selecting, selecting all, and batch-pausing/resuming Workers; also removed the corresponding batch-control APIs and mock contracts.
- Removed token-usage badges and tooltips from the Worker list rows (though the underlying, comprehensive token ledger and task-aggregation APIs remain intact).

#### LLM

#### New Features

- Tasks now support an ordered chain of LLM configurations. The system automatically switches to the next configuration if a provider’s quota is exhausted, while persisting the current configuration, exhaustion status, and a summary of any errors.
- For both running and paused tasks, users can now edit the entire LLM configuration chain, reorder configurations, or manually switch the active configuration; changes take effect starting from the next LLM call.
- Automatic switches, manual switches, and full-chain exhaustion events are recorded as structured system activities, with de-duplicated notifications surfaced via the task activity stream.
- Added an interface to parse the LLM configuration and model assigned to specific roles (Main Agent, Planner, or Worker) for their next respective invocation.
- Introduced an optional global LLM Pool, supporting configurable invocation order, fallback models for failures, health monitoring, cooldown/recovery periods, and manual resets.
- Added a persistent LLM usage ledger that aggregates input, output, and cached tokens, broken down by task, session, model, and configuration. #### Modified Features

- Goal decomposition, the Planner, the Worker, and the main Agent now share a task-level LLM runtime (see below for resolution priority).
- Failover is triggered only by explicit quota, balance, or billing errors; standard rate-limiting, authentication, network, server-side, or context-related errors do not trigger a failover.
- The LLM configuration page has been redesigned as a list of configuration cards with an edit drawer on the right. It now includes settings for pool polling order, priority, exclusions, health status, and recovery actions.
- Configuration chain exhaustion messages now support line wrapping for narrow screens. The current model indicator has been changed from an icon in the session list to a text label next to the session title, accompanied by a full tooltip.
- The resolution order for LLM assignments across roles within a task is now: "Agent-specific binding → Task configuration chain → Global configuration." Roles with an explicitly bound model will always use that model; if no model is bound, the system falls back to the task configuration chain, and subsequently to the global configuration if the task chain is empty.
- Leaving the outbound proxy field blank now results in a direct connection; the system will no longer fall back to `HTTP_PROXY` or `HTTPS_PROXY` environment variables (explicit `DRACOS_LLM_PROXY` settings remain unaffected). The proxy input field now supports `socks5://user:pass@host:port` formats, including credentials.

#### Fixed Issues

- Transient streaming failures occurring before any output is generated are now handled via a safe backoff-and-retry mechanism on the same provider. This significantly reduces instances where a task terminates prematurely—after executing only one or two tools—without a summary, resulting in a final `model_error` status. Deterministic errors (such as exhausted quotas, excessive context length, or 4xx-series HTTP errors) are not retried; instead, they are handled by the failover or context-compression recovery mechanisms, respectively.

#### Removed Features

- Removed the LLM-specific icons from the session list to prevent confusion with Worker status icons.

### UI

#### New Features

- Tasks now support global categories—create, rename, delete, and filter them; you can assign a category directly when creating a new task.
- Added CRUD operations and a right-hand management drawer for global task templates. When creating a task, you can load preset descriptions and objectives, or save your current content as a new template.
- New tasks can be linked to multiple source tasks and enterprise asset scopes. The enterprise scope input uses a single multi-line text box that automatically identifies domains, URLs, IPs, CIDR blocks, ICP filings, and enterprise-related keywords.
- Assets under test can be added or deleted in real-time, with tracking for their origin (manual, enterprise-defined, inherited, or discovered via an Agent). A summary of the current assets and their sources is displayed next to the Worker session title.
- The "Discoveries" page now groups findings by task, with independent pagination for each group. You can add descriptions to vulnerabilities and create high-priority "deep-dive" objectives.
- Conversations can now be renamed, pinned, unpinned, or deleted. In the task list, you can pause or resume multiple tasks at once on the current page.
- Traffic details and tool execution logs have been moved to a right-hand drawer. HTTP messages now include the `Host` header, with syntax highlighting for request lines, status codes, headers, JSON, and markup-based bodies.
- The task list now includes "Details" and "Pause/Resume" buttons. You can configure the "send" shortcut for conversations (e.g., `Enter` or `Cmd+Enter`) in the system settings, and a proxy input field has been added to the Web Search section.
- The badge next to the session title now displays the LLM configuration name, with the model ID moved to a hover tooltip. Tasks can now be assigned a custom name, with a corresponding "Name" column and search functionality added to the task list (falling back to the description if no name is provided).
- The "Skills" page now tracks usage frequency, the timestamp of the most recent use, and missing dependencies—making it easier to identify skills that are inactive or not properly installed.

#### Updated Features

- Task titles are now clickable links that open the task details. Task assets, enterprise assets, discovery groups, and individual vulnerabilities now utilize server-side pagination, stable sorting, and accurate total counts.
- The interface for adding enterprise assets has been moved to a right-hand drawer. Scope input is now consolidated into a single multi-line text box, featuring real-time identification, validation, and a preview of the detected asset types. - The main Agent input field now supports auto-expansion, sending via the `Enter` key, and line breaks via `Shift+Enter`; it also prevents accidental submission while using Chinese input method editors (IMEs).
- Agent previews, task reports, and related details now use a unified Markdown rendering component. Fixes have been applied to deletion confirmation dialogs, the display of long error messages, and the width of side drawers on mobile devices.
- Task template selection menus now display and allow searching by template name, while using the template ID for submission. The original system font size has been restored, and the application version is now consistently displayed as `0.3.3`.
- In the task summary and current session, token counts are highlighted only for input, cache retrieval, and output values. The "send" button has been updated to a cleaner upward-pointing arrow icon.
- The test scope in the task overview now displays the enterprise name instead of its ID.

#### Fixed Issues

- Plain text containing periods is no longer incorrectly identified as an ICP filing number.
- Resolved an issue where variable names in the directory conflicted with global runtime variables (e.g., `{{.Now}}`), causing duplicate keys to appear in the Agent editor's variable list.

#### Removed Features

- Removed the dedicated "Enter" button on task cards; users can now access task details by clicking the task title.
- Removed the "New Task" button from the dashboard, the input field for enterprise logo URLs, and the vulnerability count badges previously found at the top of the "Discover" page and within task groups.
- Reverted the 10% global font size increase. Also removed the worker selection menu, model icons, and per-row token statistics from the session list.

#### Agent

#### New Features

- New tasks can now be directly linked to multiple existing tasks. They inherit—in a read-only, real-time manner—the objectives, facts, vulnerabilities, completed intents, asset scope, and "blackboard" context from their source tasks.
- The "blackboard" reading tool allows for on-demand querying of source task nodes, facts, vulnerabilities, and execution traces. Inherited nodes are marked with their source, and any "write" tools are restricted from modifying them.
- The enterprise-scope tool now supports domains, URLs, IPs, CIDR blocks, ICP filing numbers, and enterprise keywords. Enterprise keywords serve only as hints for the Agent's scope and are not used for automatic asset attribution. - Deep-dive vulnerability operations now create high-priority manual "Worker" intents within the original task, complete with asset anchors and `derived_from` edges.
- A "Target Management" card has been added to the overview, allowing users to view, add, modify, or delete targets. Adding or modifying a target notifies the Planner and reactivates the task; deleting a target removes the target node (along with its associated edges and anchors) but does not reactivate the task.
- The primary Agent is now equipped with a `steer_work` tool by default, enabling the injection of corrective instructions into an active Worker in real-time—without interrupting the process or losing progress (while still verifying that the intent belongs to the current task).

#### Modified Functionality

- Intents from a source task are no longer propagated to the frontier of a new task; new tasks maintain their own independent exploration processes, execution queues, working directories, and conversation histories.
- Deleting an active intent no longer destroys its data. Instead, the intent is set to a `stopped` state, and the user is prompted to provide a reason for deletion. This reason is recorded as a "fact" attached to the intent and written into its payload; the Planner then triggers a perception update based on the `cancelled` status (preserving both the original intent content and the reason for deletion).
- The primary Agent’s conversation interface is now driven by a server-side activity stream, allowing for input recovery in the event of a transmission failure. When a session is opened, the view automatically scrolls to the bottom, and the final response remains visible after the details are lazily loaded.
- Pausing a task terminates current Main Agent, Planner, and Worker invocations, though users may still initiate new Main Agent orchestration sessions while the task is paused.
- Cancellation, closure, and stream interruptions now consistently preserve the actual termination reason, generated content, number of execution rounds, elapsed time, token usage, and any pending (unreturned) tool calls.

#### Removed Functionality

- Removed the "optimistic" message echo from the Main Agent client to prevent duplicate messages or cross-session stream leakage during pauses, failures, or concurrent activities.

#### Constraints

#### New Functionality

- During the target decomposition phase, operational constraints (allow/deny lists) are extracted before targets are broken down; these can also be supplemented while the primary Agent is running. Constraints are injected into the Planner and Worker system prompts with the highest priority, ensuring that exploration—whether focused on diversity or expanding the scope—strictly adheres to these defined constraints. - Added a "Constraint Management" card and corresponding APIs (create, update, delete) to the overview. Constraint injection can be toggled independently for the Planner and Worker (both enabled by default; settings are re-read each round and take effect immediately). The new `task_constraints` table is created using `CREATE TABLE IF NOT EXISTS`, ensuring it is automatically added to existing databases.

### Interception

#### New Features

- Command interception now includes a model-based fallback approval mechanism, supplementing existing regex/string-based rules. If no rules are matched, an AI model determines the action—`ALLOW`, `ASK`, or `DENY`. Fallback behavior (in case of model failure) and timeout actions are configurable. The interception page has been split into two tabs: "Interception Rules" and "Model Configuration." Model-driven decisions are labeled with a `[Model]` prefix, accompanied by the model's reasoning.

#### Bug Fixes

- Strengthened the parsing of "arbiter" (decision-maker) outputs to prevent valid `DENY` decisions from being incorrectly interpreted as `ALLOW`.

### Traffic

#### Modified Features

- Traffic recording now stores entire "exchanges" in SQLite (large payloads are offloaded to a blob store, with duplicates removed via hashing). Text-based payloads are indexed using trigram full-text search, supporting arbitrary substring and Chinese-language queries. Deletion operations have been optimized into single SQL transactions, reducing the time required from hours to milliseconds without interrupting ongoing recording. Added support for streaming downloads of large bodies and a full-text search parameter in `traffic_search`. Existing data in the file-tree structure remains accessible, searchable, and deletable—no migration required.

### Tasks and Assets

#### New Features

- Added an "Asset Coverage" toggle when creating tasks (enabled by default). When disabled: coverage metrics are neither calculated nor displayed; the situational awareness map shows only assets; `task_scope` is not automatically accumulated; and related tools are removed from the Planner and primary Agent. Enterprise associations remain unaffected by this setting.
- Added a `related` flag (default: `true`) to each asset in `insert_assets`. This flag only applies when "Asset Coverage" is enabled; if set to `false`, the asset is added to the shared asset repository but excluded from the current task's coverage metrics (e.g., for incidentally discovered side-sites or irrelevant assets). - Enterprise-scope and task-level test assets now uniformly support identification via domain names, URLs, IP addresses, CIDR blocks, ICP filings, and keyword-based text. Domain names and IP addresses can be created as or reused from global assets, while CIDR blocks, ICP filings, and keywords are maintained as context specific to the task scope.

### Build

- `build.sh --release` now supports building for Linux (amd64/arm64), macOS (amd64/arm64), and Windows (amd64) in a single execution, generating a ZIP release package that includes the `skills/` directory, configuration examples, and a README.
- The Go linker is now used to strip debug information for the ZIP release package. The use of UPX has been made an explicit, optional step to prevent segmentation faults that could occur when launching self-extracting ELF binaries in certain Linux environments.
- The release workflow includes a "smoke test" (initial startup check) for the Linux amd64 binary, and a `SHA256SUMS` file is now provided with each release package.

### Contributors

- [@neouks](https://github.com/neouks)

## [0.3.2] - 2026-08-20

### Added

- New tasks can now be linked to multiple existing tasks. They inherit—in real-time and on a read-only basis—facts, vulnerabilities, completed intents, asset scopes, and "blackboard" context from their immediate source tasks. Each new task maintains its own independent execution queue, working directory, and session history.
- Tasks now support an ordered chain of LLM configurations. If a provider's quota is exhausted, the system automatically switches to the next configuration in the chain, while persisting the current configuration state, exhaustion status, and structured audit logs of these activities.
- For active or paused tasks, users can edit the LLM configuration chain, reorder configurations, or manually switch the active configuration. Automatic switches, manual switches, and the exhaustion of the entire configuration chain are clearly indicated on the task details page.
- Active workers can now be paused, resumed, or canceled. Pausing preserves the blackboard data, while canceling triggers a transactional cleanup—removing the specific intent (once the worker stops writing) along with any directly generated facts, vulnerabilities, and execution records.
- When deleting a task, users have the option to simultaneously clean up associated assets, network traffic, vulnerabilities, and task-related files. This process includes safeguards against accidental deletion, concurrency protection, and an auditable summary of the deleted items. - Added an optional concurrency limit for tasks; new tasks exceeding this limit are queued (FIFO) and automatically initiated once execution slots become available.
- Added pagination for task assets and company assets, as well as mock contracts for task-category statistics and pagination intent.
- Added a `build.sh` script for single-binary builds, supporting static frontend export, resource embedding, cross-platform targeting, and build-version injection.

### Changed

- Task-specific explicit LLM configuration chains now coexist with the existing global LLM pool. Explicit chains continue to follow strict quota-based failover semantics; in the absence of an explicit chain, the system falls back to agent-bound or global configuration rules.
- The main agent input field now supports auto-expanding multi-line input: `Enter` sends the message, while `Shift+Enter` inserts a line break. The implementation also prevents accidental message submission while using Chinese input method editors (IMEs).
- The Planner, Worker, and main agent now share a task-level LLM runtime. For task chains, the smallest context window among the candidate models is used as a threshold for safe context compression.
- Task detail pages now reflect actual LLM invocation states (e.g., running, idle, or paused). Data derived from tasks—such as facts, vulnerabilities, intents, asset references, and graph nodes—are explicitly tagged with their source and rendered as read-only.
- Agent previews, task reports, and related detail views now utilize a unified, shared Markdown rendering component.
- LLM model configuration is now managed via cards and drawers, with the model list supporting independent scrolling within the drawer.
- Pausing a task no longer interrupts the main agent conversation; the main agent’s orchestration session remains independent of task pauses, allowing users to continue sending new messages (pausing only terminates the current, ongoing interaction round).
- The default wall-clock time limit for a single Worker execution run has been increased from 600 seconds to 1200 seconds.

### Fixed

- Removed "optimistic" (client-side) message echoing in the main agent console, switching to server-driven rendering. This resolves issues where messages could become misaligned or mixed with content from other sessions during pauses or submission failures.
- The main agent session now automatically scrolls to the bottom upon opening, ensuring the final response is fully visible. When the full content of the last response is lazily loaded and expanded, the view remains anchored to the bottom, preventing the content from being pushed off-screen. - Fixed an issue where the main Agent session would continue running after a task was paused, and ensured that the main Agent is also paused when an orchestration Agent pauses a task.
- Fixed an issue where task status badges and action button states would fall out of sync during task completion or while the Planner, Worker, or main Agent were actively running.
- Resolved potential issues—such as delayed writes to the blackboard or leftover files—arising from the intersection of Worker cancellations, task deletions, and concurrent write operations.
- Fixed issues including broken Markdown previews, text overflow in deletion confirmation dialogs, layout problems on mobile, and misalignment of certain buttons within task details.
- Added explicit termination reasons for all Agent cancellations; activity details now display the party that initiated the cancellation, the final state, the number of execution rounds, elapsed time, token usage, and any pending (unreturned) tool calls.
- Resolved a race condition where a parent context could prematurely overwrite an explicit `shutdown` reason during backend termination; also fixed an issue where Chinese activity summaries were truncated by byte count, resulting in garbled text.
- Fixed an issue where cancellation events involving partial streaming output would lose the actual termination reason, while ensuring that content generated prior to the cancellation is preserved.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@neouks](https://github.com/neouks)

[Unreleased]: https://github.com/verxel/dracos/DRACOS/compare/v0.3.10...HEAD
[0.3.10]: https://github.com/verxel/dracos/DRACOS/compare/v0.3.9...v0.3.10
[0.3.9]: https://github.com/verxel/dracos/DRACOS/compare/v0.3.8...v0.3.9
[0.3.8]: https://github.com/verxel/dracos/DRACOS/compare/v0.3.7...v0.3.8
[0.3.7]: https://github.com/verxel/dracos/DRACOS/compare/v0.3.6...v0.3.7
[0.3.6]: https://github.com/verxel/dracos/DRACOS/compare/v0.3.5...v0.3.6
[0.3.5]: https://github.com/verxel/dracos/DRACOS/compare/v0.3.4...v0.3.5
[0.3.4]: https://github.com/verxel/dracos/DRACOS/compare/v0.3.3...v0.3.4
[0.3.3]: https://github.com/verxel/dracos/DRACOS/compare/v0.3.2...v0.3.3
[0.3.2]: https://github.com/verxel/dracos/DRACOS/compare/v0.3.1...v0.3.2
