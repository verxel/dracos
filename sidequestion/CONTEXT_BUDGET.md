# Long side-question conversations and context budget

Fixed on 2026-09-11. The original implementation treated the character count of the request JSON directly as tokens and inherited the main task's 32K output reserve, so normal side questions were rejected prematurely when there was a lot of HTML, JS, and tool results.

## Open-source implementation review

- [Grok CLI side-question context](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/agent/agent.ts#L739): extracts snippets from recent user and assistant text, with a character budget of about 2000 and at most 400 characters per entry. No continuous side-question history is maintained on this path.
- [Grok CLI standalone request](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/utils/side-question.ts): independent cancellation signal; output capped at 2048 tokens when the model supports it; no tools provided.
- [Grok CLI main-session compaction](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/agent/compaction.ts): estimates tokens, retains recent content, folds new content into older summaries, and handles cross-turn truncation.
- [OpenCode session compaction](https://github.com/anomalyco/opencode/blob/b3f1a96c6dd7adeb28b36dd11add1998fc84d67b/packages/core/src/session/compaction.ts): full request estimation, output/buffer reserve, recent content plus a rolling summary, and tool-free summary requests; this implementation defaults to a recent budget of 8000 and a summary output cap of 4096 tokens.
- [OpenCode overflow recovery](https://github.com/anomalyco/opencode/blob/b3f1a96c6dd7adeb28b36dd11add1998fc84d67b/packages/core/src/session/runner/llm.ts): overflow recovery is attempted only when assistant output has not yet started, and the recovered call does not re-enter the same overflow recovery path.

DRACOS draws on the approaches of an independent output budget, recent content plus a rolling summary, and bounded recovery. It keeps norma v0.3.6 structured messages and tool pairing, does not copy Grok's text excerpts, and does not write OpenCode's main-session compaction events into the DRACOS main transcript.

## Request budget and execution

- Messages follow norma's UTF-8 byte estimation per content block with a 4/3 margin; system prompt, tool schemas, and message wrapping overhead are counted additionally. The estimate is not an exact model token count.
- Side-question output is capped at 8192 tokens by default and never exceeds the output limit already set in the main profile. The service environment variable `DRACOS_BTW_MAX_OUTPUT_TOKENS` can set a cap between 256 and 32768; the product default model and main task parameters are not modified.
- The input budget is the context window minus the output cap and a safety margin; an unknown window uses the platform default of 200K. The safety margin is 5% of the window, with a minimum of 128 and a maximum of 8192 tokens.
- Successful Q&A pairs are loaded in batches of at most 20 by increasing ordinal. At most 20 pairs are kept in original form, with a token budget of at most 1/4 of the input budget and no more than 16K.
- Q&A pairs beyond that update a rolling summary. The summary carries historical sources and context timestamps; historical assistant answers are not equivalent to new tool evidence, and in a conflict the latest main snapshot takes precedence.
- When the main context is still too long, only older messages in the copy are summarized, keeping at most 8K tokens of recent content; cut points never split a tool call from its result. An oversized pair goes into the summary in full.
- Summary input is chunked safely by UTF-8 against the actual remaining window, with an output cap of 2048 tokens; empty summaries, truncation, tool calls, or exceeding the summary budget all prevent caching. A single side question allows at most 12 summary calls and is subject to the same 120-second timeout; hitting the limit fails explicitly rather than looping indefinitely.
- If the model first returns a context-limit error and has not yet emitted text or a tool call, it retries at most once after further reduction; if the estimated size has not decreased, recovery stops immediately. Other model errors and partial streaming output do not trigger this recovery.
- All usage obtained, including from summaries, failed attempts, and cancellation, is accumulated into the same side-question request. When the provider does not return usage, only zero can be recorded; estimates must not be disguised as actual usage.

## Persistence and UI

`side_question_sessions.memory` stores the summary of older Q&A pairs, the covered ordinals, and main-context summaries cached by snapshot identity. `side_question_requests.context_info` stores the preparation stage, the number of pairs actually replayed, summary usage, and budget estimates.

Summaries are saved only while the original request is still running and the cleanup version matches; clearing also removes the cache, and late writes cannot restore cleared data. A new snapshot does not reuse an old snapshot's summary. Summary fields are saved with v3 task archives; when restoring an old v3 archive missing these fields, an empty object is filled in, and v1/v2 remain compatible.

POST first accepts and returns the request; preparation and compaction run in the background without holding an admission lock or a database transaction. SSE/history shows the preparing, organizing Q&A, compacting copy, and answering stages; a compaction failure is saved as the failed terminal state of that side-question request. The frontend keeps the error and restores the draft of the failed question instead of covering the input box with a floating notification; history polling no longer clears submission errors.

## Verification record

- Replay of 19/20/21/50 pairs, retention of older conclusions across 20 pairs, and summary cache reuse after restart: automated pass.
- Very long Chinese answers and code context, chunked request budgets, tool pairing, unchanged snapshots, and cache invalidation on a new snapshot: automated pass.
- Summary failure/cancellation/truncation/oversize/tool return, clear races, call limits, single overflow recovery only, and no retry on partial streams: automated pass.
- Pagination, restart, v1/v2/v3 archives, archive restore of summary cache and budget metadata, old v3 archives missing new fields, and 20 parent sessions sharing four concurrency slots with a dedicated PostgreSQL instance: pass.
- Candidate Go service build, frontend TypeScript checks, Biome checks on modified components, and Next.js production build in a separate directory: pass.
- The in-app browser used a standalone UI fixture at 1280×720 and 390×844 to verify the organizing stage, summary scope hints, draft restoration after failure, absence of floating error notifications, no horizontal overflow, and no console errors. The temporary fixture was removed.
- Read-only replay of an existing local Worker snapshot passed the new budget check; for example, Worker #3's 293085-character snapshot is no longer wrongly rejected by local character counting. This item involved no external model calls.
- The real conversation test that would have sent a private Worker snapshot to Grok was rejected by automated approval review, was not executed, and is not counted as a pass.
- At 00:37 on 2026-09-11 the local backend was restarted at the user's request, reusing the original database, data directory, and login configuration. The running file matched the candidate binary's SHA-256; `/api/health` returned normal for both the backend and the frontend proxy.

Verification commands (using only a separate test database):

```sh
go test -race ./sidequestion ./db ./server -run 'TestSide|TestCheckpoint|TestSnapshot|TestBuildRequest|TestService|TestMainSide|TestTaskArchive' -count=1
go build ./cmd/dracos
npx tsc --noEmit
npm run build -- --webpack
```

The frontend production build used a separate copy to avoid overwriting the currently previewed `.next`. The candidate service was located at `/private/tmp/dracos-btw-budget-candidate`, copied to `/private/tmp/dracos-btw-preview/dracos`, and started; the original binary was backed up as `dracos.before-context-budget` in the same directory.
