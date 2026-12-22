# MA8: bounded geometric grouped-journal recovery scratch

Independent engine patch on exact DF135 owner 6a8f18084021014b79f5b379c56c77554baa746e. This is the remaining MA8 scanJournalGroups workspace-growth direction, not the already independently accepted quarantine copy (002). The incumbent allocates exactly the next larger group size, even when legal group sizes increase gradually. Retain bounded 25% geometric headroom when growth is needed, capped by the existing format maximum; a large jump still allocates exactly the requested size when it exceeds growth. The following full read overwrites the workspace, so the prior group bytes are not copied. Every structural, sequence, checksum, replay, failure, and recovery check remains identical. No on-disk or write-policy change.

## Actual native grouped writer and replay

The fixture creates an ordinary valid grouped journal header, uses the native Journal appendFrames writer with actual root-descriptor payloads, closes the writer, and scans the real file. The callback checks complete sequence and payload digest for all records. No synthetic byte allocator is benchmarked. Two rotated stock/candidate pairs, four native scans each, exact full sequence and payload digest; fixed and jump controls comprise the native data, not just allocation math.

| Cohort | Journal bytes | Stock allocated | Candidate allocated |
|---|---:|---:|---:|
| Gradually growing groups | 45,893,680 | 47.07 MB | 16.43 MB |
| Fixed group size | 44,503,088 | 2.44 MB | 2.44 MB |
| Rotating group sizes | 45,893,680 | 26.13 MB | 9.83 MB |
| Two large jumps | 8,173,872 | 3.92 MB | 3.92 MB |

The growth lane reduces allocation traffic ~65%; rotating ~62%; fixed and jump controls unchanged. Actual elapsed results are mixed across repeated trials; no universal speed or RSS claim. Peak reusable scratch may be at most 25% greater than the largest required group, capped by the existing 32 MiB group bound. This is a deliberate workspace tradeoff for older grouped journals; the current default split/transaction writer is unchanged.

Six native focused existing checks passed both ordinary and actual ZEROS3_G1_RETIRE_ALL=1 (group replay, grouped golden, sync failure, feature gate, DF75 shared-view and root-group cut). Initial test harness setup failed equally on both arms because it had not created the initial journal file; retained raw receipts, fixed using the native grouped header and reran both. All actual measured lanes and independent replay pass. No concurrent scratch reuse or change to fault/acknowledgement boundaries.

Reproduce by applying changes.patch to the exact owner, copying the independent test and running go test -v -run '^TestBacklogJournal73$' zeros3.go zeros3_backlog_journal73_test.go on each arm. Native focus test names and raw logs are preserved. No cumulative artifact touched.
