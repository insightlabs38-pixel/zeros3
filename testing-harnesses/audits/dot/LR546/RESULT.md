# LR546 | Discard geometry on pinned ZeroS3 source histories

Re-test LR544 with actual source as object contents: DF58, DF60 and DF61 copies of the engine, primary tests, README and operations guide. Pins and file hashes in `raw/input.log`. Stock DF77/78 writer, history prune and reopen. Full immutable packs were verified, and no pack bytes were altered.

| Layout | Allocated pack bytes, all | 4 KiB eligible | 16 KiB eligible | 64 KiB eligible |
|---|---:|---:|---:|---:|
| Seal by revision | 8,564,736 | 1,945,600 | 1,753,088 | 1,310,720 |
| Continuous ingestion | 8,556,544 | 1,945,600 | 1,753,088 | 1,310,720 |
| Retain one historical version | 8,564,736 | 1,200,128 | 1,114,112 | 786,432 |

Shared content constrains eligibility but does not remove it in this history: the 4 KiB mixed-pack upper bounds are 22.7% of all allocated pack bytes after full historic expiry and 14.0% with one historical version retained. The ordering arms happened to have the same aligned totals. All 12 signed range receipts matched. These are geometry and liveness results, not physical reclaim, and the current authenticated pack format cannot discard ranges in place. Compare against actual stock repack, with full-byte checks, before treating the bound as a novel storage opportunity.

To regenerate the source corpus: obtain each immutable GitHub release archive using the SHA and repo in the input receipt, name the files as in `prepare.py`, and verify the generated `raw/input.log` against the checked-in receipt before running the fixture.
