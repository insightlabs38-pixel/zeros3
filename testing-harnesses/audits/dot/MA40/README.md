# MA40: Zstd frame, inverse tables, and exact replay

Reviewed 2,236 physical lines, DF38 72407–74642. Measured against the verified LR28 core atop closed DF38, without its optional frame model retention. No engine source or default is changed on audit/dot. No compressed bytes or wire/IR/index formats changed in tested candidates.

| Isolated change | Verified observation |
|---|---|
| Parser-owned decoded triplets | Nginx 4.31 MB/op less allocation in both mode settings; Zstd source 2.51 MB/op less. Keeping scratch for the entire parser retained 142–148 kB into a raw tail. Prefer frame scope. |
| Compact FSE inverse | Exclude unoccupied or single-state rows; direct exact transition for a single state. Nginx parser saved 1.12 MB/op, whole replay saved 1.11 MB/op. Occupancy economics also held in two new encoder lanes. |
| Pre-initialize predefined inverses | Avoid changes to shared inverse state after publication; no stable CPU effect from this control alone. |
| Append sequence bits to final block | Nginx parse and whole replay saved about 0.96 MB/op; CPU inconclusive. |
| Use already validated tables for parse proof | Nginx 2,548 fewer allocations, Zstd source 2,855 fewer. Aggregate fixed work CPU −4.1% median, five of five pairs. Independent replay parsing and original-byte comparison remain. |
| Reuse plaintext block slice in ranges | Nginx 256 KiB range allocates 6.83→4.44 MB explicit and 38.87→36.47 MB modeled. No allocation improvement for the 4 KiB cell. |
| Replay-frame triplet scratch | Nginx whole replay saved 4.31 MB/op with or without the model. At 256 KiB it saved 0.98 MB/op; 4 KiB allocation stayed unchanged. |

The four-change native composition (excluding the independent range/replay extensions) cut nginx parse from 48.42 to 40.57 MB modeled and 23.08 to 15.23 MB explicit. Across Lua, nginx, and Zstd source, the modeled savings were 8.5–16.2%; explicit savings were 23.7–34.0%. Nginx full replay fell 4.7% modeled and 12.5% explicit. Aggregate CPU for the composition was mixed (3/5 favorable); do not infer service throughput.

Independent checks retained SHA-256 of compressed and plaintext bytes, the skeleton, decision units, unit sizes, checkpoints and stats. Eight fixtures were exact in both settings, including held-out Go net/http compressed separately at levels 1 and 16. Six anchored suffix cells preserved the byte stream. The six primary inputs include transformed and raw blocks, but did not produce a fallback block, so this is not a fallback corpus claim.

See NATIVE_RESULTS, SCOPE_READ and REPRODUCE for traced ownership and paired evidence. Range wins in this report concern in-process replay, not signed service latency.

LR29 lead: a modeled 4 KiB range still allocates 32.26 MB, versus 0.223 MB when explicit. The allocation-only scratch changes do not address that setup cost. Investigate exact checkpoint reach, entropy restart and selective explicit coding before changing layout. For range growth on greater extents, the reuse changes already remove measured churn.

The final composition passed focused Go race tests (including six concurrent exact archive jobs), the anchored and multi-frame controls, 48 authenticated scratch-store operations across two native Zstd releases, deep store verification, the existing reach smoke, and the single-file standard-library build. It clears parser scratch at frame boundaries, unlike the stream-owned measurement control. Neither the paired four-change results nor this correctness qualification imply a service speedup.

Frame scope removed the raw-tail retention: median live-heap delta was 3.276 MB stock, 3.423 MB with stream-owned scratch, and 3.276 MB with the final composition. Forced GC at the raw-frame writer boundary was a separate three-process diagnostic, not a time benchmark.

Three separately paired reruns of the final source confirmed the parse allocations and measured whole nginx replay 44.43→38.05 MB modeled and 16.51→10.13 MB explicit. A 256 KiB nginx range was 38.87→34.90 MB modeled and 6.83→2.86 MB explicit. The modeled 4 KiB range remained ~32.26 MB, the next research target. These are incremental to LR28, so do not add their percentages to earlier results.
