# MA182: recycle all acquired pipeline buffers
**Selected audit patch.** The availability queue only knows about batches released by every consumer. An early read failure may stop the producer before it releases its buffer; a sink failure may skip the release of the batch the writer was handling and a queued sibling. Track the six buffers the request acquired and return each one exactly once after the existing worker joins. No change to chunking, SHA/MD5, staging, buffering limits, cancellation, or publication. This fixes avoidable allocation churn, not a permanently retained heap.

| Isolated path | P2 allocated bytes/op before → after | P2 ms/op before → after |
|---|---:|---:|
| First read fails | 793,329 → 4,747 | 0.084 → 0.007 |
| Late read fails | 1,580,689 → 19,793 | 2.32 → 2.21 |
| Sink write fails | 1,588,853 → 14,678 | 1.88 → 1.61 |
| Sink flush fails | 106,617 → 12,348 | 5.54 → 5.30 |
| Success | 12,148 → 45,202 | 6.14 → 6.06 |

Three independent paired benchmark processes. The separate pinned P4 control measured 798,058 → 4,774 B for first read failure, 1,578,661 → 5,264 B for sink write failure, and 4.72 → 4.53 ms for success. Successful allocations varied between Ps and are not the optimization target. Benchmarks run the real pipeline with local controlled reader/sink outcomes, not an HTTP throughput claim.

Qualification: 18 focused native tests and 5 race tests passed, including cancellation, concurrent signed uploads, and real storage staging cleanup. Exact patch reapplication, standalone build, and vet also passed.
