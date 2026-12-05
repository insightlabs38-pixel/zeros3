# MA49 exact multi-base construction and pricing
**PARTIAL: lower allocation, no native CPU win.** The selected patch keeps the same format, candidate selection, physical pricing and published bytes. The reference includes matcher workspace, per-target decoded membership and pin-price scratch, and one serial price compressor per planner pass. Conversion workspace and single-worker scheduling remain separate ablations.

| Isolated scenario | Original → selected or ablated |
|---|---:|
| 384-authentic-literal refinement | 329,856 → 213,840 B/op, 913 → 7 allocations |
| Eight prices with targets of 1,024 refs, already-pinned synthetic accounting | 658,816 → 84,864 B/op from membership alone |
| Eight prices with unpinned 4,093-ref synthetic accounting extreme | 29.81 → 2.88 MB/op |
| Authentic recompressed candidate construction; compressor reuse alone | 5.34 → 4.37 MB/op |

**Complete warm native planner, authentic snapshot bases and delta targets:**

| Targets and pricing | Original → selected allocation | Median local wall time |
|---|---:|---:|
| 4, current | 63.79 → 63.78 MB/op (0.0% lower) | 229.2 → 235.5 ms |
| 4, recompressed | 71.13 → 65.74 MB/op (7.6% lower) | 276.0 → 246.7 ms |
| 12, current | 94.81 → 95.35 MB/op (0.6% higher) | 352.9 → 409.1 ms |
| 12, recompressed | 111.39 → 97.39 MB/op (12.6% lower) | 387.3 → 487.7 ms |

**12-target process-CPU confirmation (3 × 4 iterations):**
- recompressed: 411.4 ms stock, 434.1 ms compressor-only, 442.0 ms selected. Process CPU excludes time the process was not scheduled; it is not end-user latency.
- current: 411.2 ms stock, 440.4 ms compressor-only, 458.3 ms selected. Process CPU excludes time the process was not scheduled; it is not end-user latency.

Exactness: three refinement families reconstructed independently; original and altered delta/blob/record and price receipts are identical, including repeated recompression at 1/3 workers. Dry and applied full plans, stored two-base records, current whole/range reads, and older retained snapshots all matched in the crossed loose/grouped × current/recompressed grid. Targeted lifecycle, reuse, refusal, reserve, windowed and race checks plus standalone build passed.

These are allocation and local wall-time measurements, not a claim about peak RSS or fewer physical bytes. Recompressing now retains one reused flate workspace for the serial planner's lifetime. The CPU recheck still had higher medians in both complete-planner modes; declining to recommend the composition by default. The raw-policy compressor-only control also shifted despite returning nil, so the local timing cannot isolate a causal slowdown to the patch. No new path bypasses source feasibility checks, staged-capacity checks, proof, or metadata validation.
