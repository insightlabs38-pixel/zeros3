# MA2785: native owner comparison for lazy copy selection

Exact pinned engine compared with a no-counter, no-environment-switch
version of MA2783. Frozen 524,288-record synthetic large store, authentic
libarchive corpus in native mixed levels and one resident level, and a
fresh native cold-only store built from the same authentic records. Six
reversed-order pairs per shape; each process checked 24,576 requests per
hit-rate lane. Every successful record matched source bytes and every absent
record returned not found. Pack and locator hashes were unchanged.

| Shape | Candidate CPU ratio at 0% / 30% / 100% hit |
|---|---:|
| Large, multi-level | 0.990 / 0.892 / 0.870 |
| Archives, multi-level | 0.999 / 0.970 / 1.026 |
| Archives, single-level | 1.032 / 0.841 / 0.995 |
| Archives, cold-only | 0.934 / 0.996 / 1.054 |

Large mixed and all-hit won in 5/6 pairs (wall median 0.879/0.877).
No control crossed the preregistered >8% and at least five losses of
six gate, but cold all-hit varied and the archive demand lane did not
reproduce the same-binary gain. Allocations flat. The single-level
mixed figure had two paired losses, not a reliable improvement.
Preserve candidate as a large-locator point-read option for independent
qualification; do not claim a signed S3 win or change the default here.
Fixture bootstrap initially needed tier roots before raising format;
successful native seed checks include 98,304 persisted locator rows.
See MA2784 for signed evidence and raw summary for all paired samples.
