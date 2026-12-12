# MA2358: whole-record prefetch should not open a partial-read index

Source inspection on pinned DF82/83: `prefetchRemote` calls `remoteSpanRange` before its Boolean condition tests whether the request covers only part of the chunk. For a whole record it throws away the result and always chooses the existing header+payload fetch. In the stock engine, computing the discarded result may load a local sidecar and parse its authenticated block table.

Test one change only: check partial coverage before entering the sidecar path. Existing partial-span and whole header+payload planning, validation, digest checks and returned bytes must stay exact. A/A stock, bounded benchmark client, cold and warm repeated and rotated 4 KiB plus whole signed lanes with exact response bodies; report index-cache slots, remote bytes and CPU separately. Qualification and results are pending. This is independent of the MA2356 scratch experiment.

## First signed replay

All 21,600 bodies and status codes matched. Both stock arms and the candidate moved the same remote payload bytes and recorded the same GET counts in every fixture/lane median. Whole allocation counts fell approximately 1.5–2.0%, but process CPU changed in both directions and was sometimes inside the A/A spread. This test ordered short reads before the corresponding whole lane and did not reset the global parsed index cache. As a result its four occupied index slots in all whole arms are **not** a test of cold sideload avoidance. MA2362 resets the actual parsed map and measures occupied bytes under the mutex before interpreting that mechanism. No clean patch selected yet.

Reproduce using `bash ma2358/run.sh` and `python3 ma2358/analyze.py ma2358/raw/native.log`. The raw log is split gzip/base64 with decoded SHA-256.
