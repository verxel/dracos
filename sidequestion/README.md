# DRACOS `/btw`

Regular chats, a task's MainAgent, and the current task's own Worker support independent side questions. Type `/btw question` in the main input to submit; an empty `/btw` or the "Side question" button opens the history. Desktop uses a resizable sidebar, mobile uses a Drawer.

A side answer is generated from an agent context snapshot taken at submission time and supports streaming, follow-ups, stopping, and clearing. Closing the panel, refreshing the page, or disconnecting SSE does not cancel the model request. Stopping affects only the current side question; clearing cancels the side question and deletes its history while preserving the main context snapshot.

## Implementation boundaries

Reuses Go, norma v0.3.7, Next.js, and the existing Markdown / ResizablePanel / Drawer / AlertDialog components; norma source was not modified and no dependencies were added for side questions. The planner, Workers inherited from other tasks, and upgrading tool-type subtasks are out of scope.

```mermaid
flowchart LR
    A[Main agent QueryDeps] --> B[Actual provider binding]
    B --> C[Immutable structured snapshot]
    B --> D[Main agent normal tool loop]
    C --> E[(PostgreSQL latest snapshot)]
    E --> F[Snapshot + recent successful side Q&A + question]
    F --> G[SideQuestionService single provider request]
    G --> H[(Separate side-question history and usage)]
    H --> I[Accumulated answer SSE / side-question panel]
```

- `capture.go` marks main-loop requests only at `Options.Deps.CallModel / CallModelSync`. The provider decorator sits inside the concrete model, after outer pool selection, so the actually selected model is recorded; compaction and summary requests do not overwrite the snapshot.
- Snapshots are published at request start, on a complete model reply, and at terminal run state. A partially generated reply is not published; tool calls stay paired through norma's `MessagesForAPI`, and tool results enter the snapshot on the next main model request or at terminal state. A stream abort keeps the last valid boundary.
- Snapshots preserve structured messages, system prompt, tool definitions, and generation parameters through a JSON deep copy. Model inference holds no snapshot lock or database transaction.
- `SideQuestionService` calls the concrete provider; it generates a side-question summary when needed, and the final answer is retried once after reduction only when the first attempt exceeds the context limit and has emitted no text or tool call. It creates no agent session, hooks into no tool executor, main transcript, activity stream, or task graph, and does not go through the task model-switch chain. Tool definitions are kept in the answer for compatibility with existing structured tool context; summary requests provide no tools. Newly returned tool calls have no execution path.
- One running request per parent session, at most four per service process, with a 120-second timeout per request. Side questions use an independent cancellation context under the service lifecycle.
- Side-question requests keep a model-profile reference and a non-sensitive identity summary; credentials are taken from the existing profile at request time. If the profile is deleted, or identity fields such as model, protocol, or address change, the main agent must be run first to update the snapshot. Tests do not change the product default model.

## Persistence and recovery

`db/schema.sql` automatically creates `side_question_sessions` and `side_question_requests`. The former stores the parent resource, latest snapshot, run number, version, and cleanup version; the latter stores the question, accumulated answer, status, model, snapshot time, usage, event sequence, and pagination sequence.

The parent session key uses the conversation ID, or task ID + exploration ID + intent ID. Workers are not named with reusable execution slots.

Snapshots are written merged per parent session, flushed every 250 ms, with the database comparing `(run_id, version)` to prevent an older version from overwriting. The selected snapshot is saved again before a side question is submitted. After a successful save, the large in-memory snapshot is released; on failure the pending version is kept. The accumulated answer is written at most every 250 ms as streaming events arrive, saved immediately at terminal state, and retried a limited number of times on database errors.

On service startup, leftover `running` requests are marked `interrupted`, keeping the already-persisted partial answer and usage, without automatically replaying the request. The most recently saved context can be used directly for the next question. When an old session has no snapshot, the main agent must be run first; context is not rebuilt from UI activity records.

Clearing increments the cleanup version and deletes requests; a conditional update prevents late callbacks from writing back. Physical parent resource deletion relies on foreign-key cascade, while Worker soft deletion removes side-question data in the same transaction and rejects later late snapshots. Task archiving first blocks new requests, waits for the main flow to stop, cancels and waits for side-question data to persist; the archive format is v3, while v1/v2 archives without side-question tables remain compatible.

History is saved in full and returns at most 20 items per page using an ordinal cursor. Model requests replay at most the 20 most recent successful Q&A pairs verbatim, with the replay volume also limited by token budget; older Q&A pairs are kept in a separate rolling summary. When the main context exceeds the budget, only the older part of the side-question copy is summarized, retaining recent structured tool calls and results. Summaries, preparation progress, and usage are all subject to the side question's concurrency, cancellation, and 120-second timeout limits. See [Context budget and open-source references](CONTEXT_BUDGET.md).

## HTTP contract

The following paths act as `{parent}`, using the existing authentication and resource validation:

- `/api/conversations/{id}`
- `/api/tasks/{id}/chat`
- `/api/tasks/{id}/intents/{iid}`

| Request | Response and behavior |
| --- | --- |
| `GET {parent}/side-questions?before={ordinal}` | `items` ordered newest first, independent `current` running status, `snapshot` metadata, `next_cursor`; a cursor of 0 means the newest page / no next page |
| `POST {parent}/side-questions` | JSON `{ "question": "…", "client_request_id": "UUID" }`; a new request returns 202 and the request object; the same ID and question return the existing object with 200 |
| `DELETE {parent}/side-questions` | Cancels and clears side questions for the current parent session |
| `GET /api/side-questions/{requestID}/events` | `snapshot` SSE events, `id` is an increasing sequence, `data` is the full accumulated request object; `cleared` is sent on clear |
| `POST /api/side-questions/{requestID}/cancel` | Explicit cancellation; terminal state can be read from history or SSE |

Questions are limited to 4000 characters. Missing snapshot, changed model profile, a busy parent session, or an idempotency ID conflict return 409; the global concurrency limit returns 429. Every SSE connection first sends the accumulated state and does not rely on text fragments the client received earlier. The frontend merges by request ID + sequence and discards stale callbacks when switching parent sessions or clearing.

## Verification and references

Automated checks, real model usage, and known limitations are in [VALIDATION.md](VALIDATION.md).

For the standalone request see [Grok CLI side-question.ts (pinned commit)](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/utils/side-question.ts), and for run isolation see [OpenCode (pinned commit)](https://github.com/anomalyco/opencode/tree/b3f1a96c6dd7adeb28b36dd11add1998fc84d67b). DRACOS context uses norma's structured messages and does not assemble text from frontend logs.
