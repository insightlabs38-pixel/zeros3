# LR493: installed recency schedule validates the cache model, not a warm-host win

In a test-only DF71/72 dispatcher, recent published packs took their normal liveness reads first, only when their staged entry IDs and tiers exactly matched the original need slice. Original result/error order and every independent read, digest check, and publication gate stayed intact. Both eight-pack cohorts used this dispatcher; both one-pack cohorts correctly fell back. All eight reopens passed deep verification with identical pack identities within each pair and exact sampled objects.

| Actual wrapped read order replayed in a 4 KiB-page LRU | Cache cap | Stock fills | Recency fills |
|---|---:|---:|---:|
| Wide raw | 4 MiB | 4,104 | 3,591 |
| Wide raw | 8 MiB | 4,104 | 2,565 |
| Wide coded | 4 MiB | 1,367 | 513 |
| Wide coded | 8 MiB | 0 | 0 |

The modeled gains survive the installed read order rather than relying on an oracle. Both active pairs returned the same logical stage, proof, and liveness bytes. One small coded fallback trace was naturally different at the wrapper despite no dispatch change; do not credit that to the prototype. On the actual host, every page of every newly published output was resident before the reread in both arms (all eight probes, no errors). Thus this does not show fewer device reads or better latency on the host, and it does not justify changing the default. A real constrained-residency trial would be needed for that claim.

[Method](METHOD.md), [replay table](comparison.log) and all normalized traces are included. Decode the traces with `base64 -d NAME.csv.gz.b64 | gzip -d > NAME.csv` and run `python3 compare.py DIRECTORY`.
