# LR248: bound the cold read before choosing a dictionary

**Completed, no change selected.** On pinned curl and nginx release pairs, native libzstd 1.5.7 encoded two disjoint 3 MiB plaintext windows per family, with 4/16 KiB targets and 16/64 KiB prior frames. For each target frame the encoder chooses independent, same-relative-position, or file-aligned dictionary reuse. It must pay the chosen target bytes, modeled framing/anchor metadata, and any cold prior frame before meeting a hard per-frame ratio to independent compression. All 96 configurations passed 512 exact 4 KiB checks each (49,152 total); each bounded request also verified its cold-byte inequality.

| Hard cold ratio | Smaller target cells / 16 | Median target saving | Max target saving | Still smaller if required prior frames must be retained |
|---|---:|---:|---:|---:|
| 1× | 0 | 0% | 0% | 0 |
| 1.5× | 4 | 0% | 77.8% | 0 |
| 2× | 7 | 0% | 82.5% | 0 |
| 3× | 13 | 3.9% | 88.1% | 0 |
| 6× | 14 | 46.0% | 88.2% | 1 |
| Uncapped | 16 | 80.6% | 95.4% | 7 |

At 16 KiB on both sides and budget 1.5×, early curl shrank from 825,004 to 183,393 B, but added 800,516 B on prior expiry; cold p95 was 13,490 vs 10,779 B (1.25×). Later nginx shrank from 672,325 to 324,682 B, but added 569,702 B on expiry; cold p95 was 10,477 vs 7,579 B (1.38×). So aggressive reuse is worth considering only where earlier data is already expected to remain, and even then there was no universal benefit under a cold cap. Charged frame bytes are not wall latency, remote request counts, or physical engine allocation. This is plaintext recompression, not a way to shrink the exact original gzip bytes. Reproduce via PLAN.md; raw/cold-budget.jsonl retains all cells.
