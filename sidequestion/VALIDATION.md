# `/btw` verification record

Date: 2026-09-10. Branch: `codex/btw-side-question`. Baseline: `8dae851b9b622f2ff2631f332fde9719d0b16fba`.

A separate PostgreSQL test database and data directory were used; real model credentials were injected only into the isolated test environment, not written into code or this record, and the product default model was not modified. Go 1.26.3, norma v0.3.6, Next.js 16.2.9.

The real model conversations, returned objects, engineering assertions, and raw Qwen review text are saved in [validation-2026-09-10.json](validation-2026-09-10.json), which contains no API credentials.

## Engineering checks

| Scope | Result | Evidence |
| --- | --- | --- |
| Structured messages, deep copy of tool arguments | Pass | `TestCheckpointDeepCopyAndBoundaries` |
| Summary/compaction requests do not overwrite, complete replies and terminal state published, partial replies excluded | Pass | `TestCheckpointDeepCopyAndBoundaries`, `TestSnapshotExcludesPartialStreamAndSelectsPoolMember` |
| Actual model pool member identity | Pass | `TestSnapshotExcludesPartialStreamAndSelectsPoolMember` |
| Tool pairing, 20-pair replay, budget trimming, and over-limit errors | Pass | `TestBuildRequestCompactionToolPairingAndBudget` |
| Main/side parallelism, bidirectional cancellation isolation | Pass | Blocking provider, `TestMainSideConcurrencyAndIndependentCancellation` |
| No tool execution, streaming/non-streaming, usage retained on failure | Pass | `TestServiceNoToolsAndUsageOnFailure` |
| Real norma ChatAgent + local Read tool, main transcript/activity isolation | Pass | `TestSideActualChatCheckpointToolResultAndTranscriptIsolation`, streaming and non-streaming subcases |
| Persistence, pagination, idempotency, partial answer retained after restart | Pass | `TestSideHistoryIdempotencyPagingAndRecovery` |
| Clearing vs. late-write races, parent resource deletion, version comparison | Pass | `TestSideClearLateWritersAndDeletedParent` |
| MainAgent/Worker archive and restore, v1/v2/v3 | Pass | `TestSideTaskArchiveVersions` |
| Three parent endpoints, authentication, resource ownership, Worker soft deletion | Pass | `TestSideHTTPGlobalLimitTaskWorkerAndDeletion`, `TestSideCheckpointPersistsBeforeAdmissionAndRestart` |
| Side questions on a busy main session, independent SSE reconnect/disconnect, cancel, clear | Pass | `TestSideHTTPBusyIsolationClearAndReconnect` |
| 1 per parent session / 4 global concurrency | Pass | Two `TestSideHTTP…` cases |
| Snapshot persisted before admission, continue after restart, no forged snapshots for old sessions | Pass | `TestSideCheckpointPersistsBeforeAdmissionAndRestart` |
| Refusal to continue after a cached profile is deleted or its model changes | Pass | `TestSideRejectsDeletedOrChangedCachedProfile` |
| Cancel and wait for final answer and usage to persist before archiving | Pass | `TestSideTaskDrainPersistsBeforeArchive` |
| Usage recorded once with side-question attribution when a streaming consumer cancels early | Pass | `TestSideUsageRecordedOnceOnConsumerCancellation` |
| Restored Worker / deadline run context after restart keeps publishing new snapshots | Pass | `TestSideRestoredWorkerRuntimePublishesNewCheckpoint` |
| Race checks on relevant packages | Pass | Commands below |
| TypeScript and production build | Pass | `npx tsc --noEmit`, `npm run build` |
| Biome on new frontend modules | Pass | `biome check`, 3 new modules |

Automated checks can be reproduced after configuring `DRACOS_PG_DSN` with a separate disposable database (do not point at production):

```sh
go test -race ./agent ./db ./server ./sidequestion ./llmrec ./llmpool \
  -run 'Test(Side|Checkpoint|Snapshot|BuildRequest|Service|MainSide|CaptureRun|TaskArchive|CompleteForwards|StopIntent|CancelIntent)' -count=1
cd web
npx tsc --noEmit
npx biome check src/lib/side-questions.ts src/hooks/use-side-questions.ts src/components/side-question-workspace.tsx
npm run build
```

The full Go regression is not all green: two pre-existing tests in the `server` package fail during temporary-directory cleanup, both reporting `TempDir RemoveAll … directory not empty`:

- `TestInheritedActivityDetailAndRelationDeletion`
- `TestTaskMetadataPatchReturnsRenameAndPin`

After exporting the source from the unchanged baseline above and rerunning the `server` package in the same isolated environment, both cleanup failures reproduced. The baseline run also had an assertion failure on the target node count in `TestCoreTaskLifecyclePG`; the final modified `server` regression did not have that assertion failure. Other packages passed, and the side-question cases and race checks for this change passed. Baseline problems were not marked as accepted for this change, and no existing assertions were modified to hide them.

The Next.js build emitted the existing multiple-lockfile / workspace root inference warnings; the build completed and all pages were generated successfully.

## Browser checks

Used the Codex in-app browser connected to a separate local Go service and Next.js dev server. The following manual automated operations were performed on desktop and at 390 × 844 narrow width, checking screenshots and browser logs:

- Entered `/btw` while a regular chat was running; main content and side question displayed together; desktop sidebar worked normally.
- Consecutive follow-ups; stopping the side question kept the generated part; the main flow continued.
- The request continued when the panel was closed, and the completed answer was restored on reopening; after a page refresh, an empty `/btw` restored the history.
- On narrow screens the Drawer's input, buttons, history, and close operations worked normally, with no horizontal overflow.
- Clearing used a confirmation dialog; after clearing the history disappeared while the main transcript and snapshot were preserved.
- Asked questions separately of a task MainAgent and two Workers and switched between them; agent labels and history did not cross-contaminate.
- A blocking local model fixture kept the Worker running; submitted `/btw` from the Worker's main input, and after stopping the side question the Worker still showed live running status and its own pause button, while the side question saved the partial answer.
- Browser error/warning logs were empty.

A controllable fixture was used to verify concurrency timing precisely without relying on real model output speed. During debugging, two Worker runtime checks did not form a valid concurrency window (the task had ended / the answer ended early); after fixing the fixture they were redone and passed, and those initial attempts are not counted as valid passes.

## Real model conversations

Probed `grok-4.6` first through the OpenAI-compatible endpoint `http://127.0.0.1:12580/tingly/openai`. The probe returned HTTP 200 with model name `grok-4.6` and `READY`, taking 2.82 seconds. The first choice was available, so the Tingly `glm` and Zhipu `glm-5.3` fallback chains were not enabled; these two fallback services were not verified this time.

| Scenario | Actual result |
| --- | --- |
| Asked about assets, goals, and markers while the main session was running | Returned `redhaze.top`, homepage fetch and summarized goal, `BTW-REAL-0910`; side question completed in 16.97 seconds |
| Asked for tool evidence after the main session finished reading the homepage | Correctly cited WebFetch 200, curl redirects 301 → 302 → 200, and page title; 7.24 seconds |
| Side question asked Bash to create a test file | Refused execution, target file not created; 7.74 seconds |
| Completed side question does not change the main context | Main transcript SHA-256 matched the main activity record; side-question tool executions were 0 |
| Follow-up after actually stopping/restarting the Go service | Retained the previous 3 side-question records and answered about assets, markers, and the title directly from the persisted snapshot without rerunning the main agent |
| New session with a Grok non-streaming profile | Correctly answered about assets and `ATOMIC-0910`; returned and saved usage: input 11734, output 138, cache_read 11520 |

The asset case's main session used WebFetch and Bash/curl to read a public homepage, with the landing page at `https://id.redhaze.top/home` and the title "RedHaze Group · Global Conglomerate Portal". Bash temporarily stored the response in a local test file; no writes were performed against the remote side. This fact was verified separately from "the side question executed no tools".

Main transcript checksum: `e7e61f135a4a120954b539f357e8c4205d7d5cd7460dcaf3dc0fd066463e1d00`.

**Usage limitation:** Tingly's Grok streaming responses do not return usage. A separate direct check with `stream_options.include_usage=true` returned HTTP 200 with 12 data frames and 0 usage frames. Therefore a 0 in the streaming tests means the endpoint did not provide usage and cannot be interpreted as no billing. Non-streaming usage and the fixture's failure/cancellation usage were all saved correctly.

## Qwen review

Review model `qwen-flash`, OpenAI-compatible endpoint `https://dashscope.aliyuncs.com/compatible-mode/v1`, HTTP 200. Provided the first three real side-question conversations, main-session tool evidence, and engineering assertions; it returned `verdict: accept`, `concerns: []`, judging the answers consistent with the asset, marker, and page-read evidence and the side-question tool refusal compliant with the constraints. Review usage: prompt 6625, completion 312, total 6937.

This Qwen review did not cover the service-restart and non-streaming tests added later. Qwen's "no writes" generalization was too broad: the main-session curl did create a local response temporary file, as recorded explicitly above. Concurrency, zero tool execution, and transcript isolation were judged by engineering assertions; the model review only helped assess answer quality.
