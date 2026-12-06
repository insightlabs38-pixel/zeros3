# MA125 complete: bound packed-stream arena waste without changing run ordering

**MA125_EFFECTIVE, with a deferred admission change.** Select patches/selected.patch on MA124. A pipelined task now uses separate bounded size classes for its one compressed-input buffer and one decode arena. It cannot take a giant buffer from the serial reader's pool. Clear a dequeued slot immediately and determine a run's logical size from the preceding and following verified manifest offsets, rather than summing each chunk. No on-disk, protocol or request-admission changes in the selected patch.

| Fragmented packed fixture | Queued logical | Owned decode backing |
|---|---:|---:|
| Base | 8.50 MiB | 32.00 MiB |
| Selected pipeline pools | 8.50 MiB | 10.00 MiB |
| Hard-cap, whole-run fit + pools | 6.375 MiB | 7.50 MiB |
| Hard-cap, equal share + pools | 8.00 MiB | 9.50 MiB |

The same four active tasks in the selected comparison needed half the compressed-input backing (1,048,752→524,288 B). These are bytes owned by completed, still-queued tasks before consumption, excluding released pools, GC, other request state, and process RSS. The selected lane returned identical bytes and performed the same pack reads, including three calls and 707,399 bytes for a separate 18.375 MiB object.

**Budget still open.** A declared 8 MiB figure admitted 15.375 MiB of logical work on the irregular compressed fixture, because the old check preceded admission of an entire run. It also admitted 59 chunks on a deliberate 127 B setting instead of only the unavoidable one. The prospective candidates enforce the strict cap except for a single indivisible chunk. Whole-run fit held 8 MiB and preserved read count but lost overlap (1.46–1.49× warm local time). Equal-share restored parallelism in the compressed case but used nine ReadAt calls instead of three at equal bytes; retain as an alternative pending mixed and high-latency testing. The selected pool patch does **not** make the old logical watermark a hard cap.

Paired quiet timing (6 × 20 iterations) was 0.990–1.051× for selected raw/DEFLATE/loose. Allocation churn is not the same as live backing: the selected DEFLATE stream allocated 1.53× more bytes across requests as size-specific pools warmed and recycled, while raw allocated 0.845× and loose was unchanged. Equal-share plus pools ran at 0.724× in packed DEFLATE but 1.078× in raw; its extra read calls and larger task/alloc count prevent a blanket default change.

**Other controls.** Clearing the pop slot was checked while its backing tail remained live. Singleton inline results saved about 299 allocations per complete loose fixture, but saved less than 0.2% of allocated bytes and enlarge the task shared by packed routes. Preserve the alternative; no universal speed claim.

**Qualification.** Native packed DEFLATE/raw and loose contents, trimmed ranges, early and repeated close, repeated EOF, queued counts, affected signed and remote reads, existing adaptive and concurrent pipeline controls, standalone vet/build, and a race run on the focused native cases. The preferred source and exact patch SHA are in raw/. Only audit/dot changed.
