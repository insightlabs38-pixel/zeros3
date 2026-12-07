# MA551: proof-only key fragments cut heap, with a separate read-path check

**Native matched result; hold this shared-row-helper version.** The reopened checkpoint still performs original CRC/order/structure, full payload checks, counts, and bucket attribution. Tested source a40a720ab809406341b71f7a161da1c7dc604d03a122423e4c48ee62b8e1d192.

The original timing harness regenerated stores in each subprocess. Although rebuilt rows and key-byte counts matched, history page boundaries and suffix-byte totals varied, so its summary correctly rejected the pairing. It is retained as a diagnostic only. The rerun generated each generation once using the baseline, copied the sealed store into each private run, required identical physical page hashes/counts between all arms, and verified identical source snapshot checksums before/after.

| Real keys across 2 buckets | Object+history rows | Full proof B/op | Payload-only B/op | Full proof CPU vs mirror alias |
|---|---:|---:|---:|---:|
| curl | 11,494 | 289,248 → 145,264 | 144,720 → 736 | 0.78–0.90× |
| nginx | 1,334 | 78,336 → 60,784 | 17,712 → 160 | 0.82–1.00× |

All matched actual pages independently decoded by the original proof and fragment proof with equal row and bucket counts. Both actual LIST corpora returned identical complete order and unchanged heap allocations. But curl LIST CPU is 1.03–1.12× the mirrored alias, and validation has isolated steeper results. The indexed row routine was refactored even for the hot unchanged consumer; isolate that cost instead of claiming no serving regression. Reusing the old hot row implementation in a follow-up is an explicit ablation. No weakened checks, wire changes, or performance claims beyond warm scopes above.

[Pin 0](frozen-0.tsv), [pin 1](frozen-1.tsv), [raw receipts](receipts.log.gz.b64) (base64 then gzip). Create initial stored source with original run, then replace its comparator source with the frozen harness and run run-frozen.sh. The tested production patch itself did not change.
