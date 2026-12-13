# Grouped compaction: victim ordering and avoid unnecessary history probes

Isolate two unchanged-output mechanisms in a same-binary matrix:
sort only selected victim groups, still in original sequence order;
and read older-location lists only for a deciding tomb frame. Keep
the winner and outside-copy check under the same read lock. Measure
a native healthy group directory (32 no-op scans) and two schedules
with multiple genuine record generations, actual retirement and
reopen. Compare every group digest and report between arms. No
change to the proof required to drop a tomb or retire a group.

The first 512-byte target / one-piece-per-record "healthy" fixture
rewrote 255 groups despite no obsolete records (see the original
attempt). The on-disk seal overhead alone pushes its frame fraction
below the incumbent threshold. Use wider records for the no-op
selector control; test the small all-live churn separately rather
than calling it a no-op or discarding the finding.
