# MA937: reuse the Git flate inflater rather than allocating one per entry
Three independent pinned real source-history Git packs, five interleaved pairs, exact verified entry IDs, CRCs, trailer and unchanged logical and physical read calls/bytes. Parse and resolve benchmark only, not full ingest or peak RSS. Reuse is scoped to the pooled request-local source wrapper. Returning the wrapper drops its original ReaderAt, and the inflater refers only to that wrapper. All existing wrapper/Adler/length/bounds and resolve proofs run.

| Parsed pack | CPU for parse | CPU for resolve | Total allocation |
|----|----:|----:|----:|
| curl 9,576 entries | .490 | .573 | .111 |
| nginx 798 entries | .665 | .797 | .292 |
| jq 632 entries | .638 | .759 | .209 |

Curl incurred roughly 872 MB of transient allocation before, 97 MB after simple inflater-only reuse. Adler-only changed allocation counts but not bytes materially; combined CPU is not uniformly better than inflater only. Qualify just the inflater reset in [MA939](../MA939/PLAN.md), separate from read windows and all format/cache policy. Run independent whole-native ingest testing before extrapolating the parser speedup to the end-to-end product.
