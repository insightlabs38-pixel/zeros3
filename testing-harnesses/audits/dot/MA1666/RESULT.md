# MA1666 | Borrowing packed manifest descriptors in batches

Full signed warm listings on stock DF77/78, with actual sealed packs created during ingestion. Compare the existing per-manifest borrow/release with holding at most the existing eight descriptor slots for blocks of 16 or 128 rows, releasing on every error and return. No digest, payload, timestamp, or cache-admission change. All 3,024 timed XML responses matched exact stock bytes.

Per wide request, descriptor cache borrows fell 1,000 → 63 → 8; allocated bytes stayed about 1.14 MB and warm median wall stayed 1.64–1.66 ms. The prefix case (512 entries) fell 512 → 32 → 4 borrows, with a modest 5% wall change. Seven-entry controls slightly worsened; delimiter had no descriptor reads. This is largely a lock-traffic reduction, not a demonstrated wide endpoint win. Holding descriptors longer adds a lifecycle tradeoff without matching latency evidence. Preserve the experiment; keep the incumbent.
