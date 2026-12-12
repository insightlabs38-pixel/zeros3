# MA2394: smaller resident anchor slots without losing any bits

Hold sampling, home slot, table capacity, order, full 24-bit tag, absolute positions, probing and verification fixed. Pack positions up to 24 bits and the original 24-bit tag into six bytes for bases through 16 MiB; through 4 GiB use seven (otherwise retain stock 64-bit slots). The offset marker is one-based; anchors require at least four base bytes, so the exact boundary base sizes do not overflow. A trailing pad makes the final load legal; writes do not touch neighboring slots. Charge the pool for the actual retained backing allocation and use the same width for admission estimates. Benefits must survive per-slot decoding cost: compare authenticated engine optimization and exact post-apply reads/deep verification on two histories, under 24 MiB and 96 MiB pool settings. An explicit boundary test checks high-bit values, empty markers and neighbors. This is an in-memory experiment; no format change.


## Result

Twenty-four fresh optimize runs and the exact slot/neighbor boundary checks passed. All applied authority record hashes, restored bytes and deep verification matched. At both tested caps and on both histories, kept plans, plan hits, source decodes and index builds were identical to stock. This is not an index-hit improvement at the endpoints.

At 96 MiB charged pool peak fell by 13.5–15.0%; median paired sampled process RSS fell only 3.4–4.2%, and CPU was 2.7–5.9% higher. At 24 MiB, the zstd-source fixture used 5.0% less total allocation, with only a 2.0% drop in paired sampled RSS; the generated fixture instead used 3.6% more sampled RSS and 6.3% more wall time by the same paired statistic. These are three pairs per lane, not a universal cost estimate.

Do not replace the stock layout on those endpoints. MA2398 sweeps the intermediate budget transition to see whether real reuse can pay for decoding costs. The six- and seven-byte branches have boundary-level slot tests; the optimize workload mostly uses objects eligible for six-byte slots, so no broad seven-byte workload-performance claim.
