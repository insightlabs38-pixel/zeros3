# LR74 complete: protect cold reads when screening native compression

**PARTIAL. No default change.** The stock order-zero gate misses some real repetition, but bypassing it is not a robust pack optimization. A DEFLATE fallback already handles much of the synthetic long-repeat gain. Incompressible data with weak local repeat evidence was expensive to trial.

| Candidate / workload | Actual authenticated result |
| --- | --- |
| Always try LZRC, first held | NYC Green −1.397%, high-quality Brotli Parquet −1.658%; libarchive and SQLite gzip changed zero archive bytes despite 16 attempted native blocks each. |
| Always try LZRC, fresh F3 PDF | −0.562% pack, but cold 4 KiB p95 fetched 2.129× the bytes. Other fresh families matched stock. |
| Exact repeat-area cover | At the 16% threshold, all 15 real held/fresh histories matched stock. At 8%, two packs improved, but savings were too small or workload-specific. |
| Sampled predictive rescue | −1.397% Green, −0.315% Brotli, −0.051% fresh F3 PDF. Encoder time over four pinned test families was 2.15–2.47× in paired runs; stock A/A was 0.959×. |
| Guard after both real codec trials | Bytes-only guard kept 6 of 7 cover improvements, all ≤0.938% per family. Guarding requests as well retained zero. The counterfactual charges two encodes. |
| Synthetic retained dictionary | Cross-context rescue 984,080 → 909,178 B, including 37,704 B for both stored copies. Cold 4 KiB p95 4,140 → 125,308 B and 2 → 4 logical operations; no production claim. |

496 main archive/codec configurations verified 4,445 stored records and 26,670 exact 4 KiB samples. The 90 guarded pack cells and five native dictionary packs also restored; scoped race and vet passed. All point prices count logical data/index-header/table requirements after pack index open, not OS calls or remote GET latency. Timings are summed encoder wall time on one CPU, not whole-application throughput. See [full literature](LITERATURE.md), [reproduction](REPRODUCE.md) and [receipts](raw/final-summary.tsv).

Preferred MA122 remains unchanged. DF44 was still active when checked and was not adopted.
