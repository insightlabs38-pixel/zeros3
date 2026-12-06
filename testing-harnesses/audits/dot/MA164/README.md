# MA164: Avoid whole-list sorts for two multipart listing paths

**Selected as a reusable patch, not landed in the engine.** ListParts
keeps the existing sorted path below 64 entries. Larger maps use a 1,256-byte
transient bitmap; maps with 1,024+ entries may probe up to 128 consecutive
positions for a page of at most 48. Unexpected historical part numbers fall
back to the original general sort, rather than making the public part-number
limit a new replay rule. No upload mutation or persistent shape changes.

ListMultipartUploads skips zero-result work only after the bucket check,
filters the exact tuple cursor during capture, and uses a bounded in-place
shortlist outside the lock only for wide **flat candidate sets**. Keep one
extra entry to preserve truncation and continuation. Delimiter groups still
use the existing logical stream and exact marker behavior.

| Durable/replayed holdout | Paired time | Allocation before → after |
|---|---:|---:|
| 64 parts, first 16 (P2) | 0.469× | 640 → 128 B |
| 5,000 dense parts, first 1,000 (P2) | 0.213× | 49,152 → 8,192 B |
| 2,400 high-cluster parts, first 1,000 (P2) | 0.202× | 28,672 → 8,192 B |
| 16,900 active uploads, first 16 (P2) | 0.204× | 572,840 → 572,784 B |
| Same fixture, near-end flat cursor | 0.246× | 310,696 → 496 B |
| Same-key continuation | 1.010× | 4,776 → 4,720 B |

The dense 16-part fast path can bypass a full scan, but timings for this
specific high-hit shortcut are not an endpoint-wide claim. Flat shortlist
performance is mostly CPU, not a material allocation reduction at the
start of the listing; early cursor filtering cuts allocation on late pages.
Both changes have independent patches for readers who want one only.
