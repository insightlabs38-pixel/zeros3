# Windowed planner reader teardown (MA49)

Pinned DF127 `16e2c0091e15e3f84b175f8d3c3f247f2bf6212c`. Existing per-reader close defers execute after deferred forced scavenging on no-publication exits. Candidate calls the existing idempotent closes before scavenging; it retains early-exit cleanup and the current applying path's earlier worker-joined closes. Shared window-cache policy, encoding, exact plan and later validation are unchanged.

The local native lab builds four 34 MiB same-key versions from a pinned source file, with 64 deterministic localized edits per revision, and runs the actual legacy authority planner. All six rotated runs passed and produced identical full plan SHA `822cca06175c32793303917d6869f628632d707ae2b0934f35ba0095ee179f8f`, two admitted forms. Original measurement command lacked /usr/bin/time; the corrected runner uses Python's child resource usage and Go runtime memory statistics.

| Process statistic | baseline median | reordered teardown median |
|---|---:|---:|
| Plan elapsed | 2.342 s | 1.942 s |
| Whole test peak RSS | 61,724 KiB | 60,872 KiB |
| End heap allocated | 23,007,912 B | 22,954,376 B |
| End heap released | 32,989,184 B | 29,466,624 B |

**Hold:** the three runs suggest less elapsed time, but peak and end heap are essentially unchanged and released heap is lower in the candidate. Compiles elsewhere on the shared host may influence timing. This does not yet establish a useful native memory reduction and does not justify treating forced scavenging as universally expensive or safe to remove. Retain the independent candidate patch and raw evidence, then remeasure isolated plan and applying exits on broader long-history shapes if memory-pressure profiling identifies a significant opportunity. No publication/proof path alteration is accepted.

Reproduce using the pinned engine plus code/zeros3_backlog_window_close_lab_test.go and the exact source input in raw/corpus.sha256; build a standalone native test and run the Python measurement wrapper selecting TestBacklogWindowCloseLifetime with ZEROS3_BACKLOG_HISTORY_SOURCE pointing to that file. Compare against code/held.patch. No full gate.
