# LR99: Front-coded predecessor order without a second full key

Replace copy + full compare with comparison of the previous key's remaining
bytes against the encoded suffix before overwriting scratch. This is exact
even for a non-maximal shared prefix, equal strings and strict-prefix endings.
A second candidate also reuses the bucket separator offset only if the
shared prefix retains it. Writer, CRC, digest, payload and restart bounds stay
unchanged; neither candidate changes checkpoint bytes or writer decisions.

| Native workload | Suffix only | Suffix + separator |
|---|---:|---:|
| Long-prefix page proof, P2 | 0.780× | 0.809× |
| Long-prefix whole proof, P2/P4 | 0.911× / 0.870× | 0.953× / 0.972× |
| Short-key page proof, P2/P4 | 0.955× / 1.068× | 1.406× / 0.881× |
| Opaque-key page proof, P2/P4 | 1.019× / 1.025× | 0.951× / 1.165× |
| Warm SharedOpen, 4,200 ordinary keys | 1.012× | 1.014× |
| Warm SharedOpen, 12,000 keys sharing ~840 extra bytes | 0.984× | 1.000× |

Times are median within-rep ratios. Actual opens used identical checkpoint
digests per fixture and retrieved object bytes after every open. There was
no reliable whole-startup or allocation win even in the long-key holdout;
the isolated page result is real but not generally transferable. 80,000
deterministic byte comparisons and all writer-generated row counts matched.
**Preserve both patches for reuse, select neither.** Move the next audit to
request-path metadata, not another whole-checkpoint micro-optimization.
