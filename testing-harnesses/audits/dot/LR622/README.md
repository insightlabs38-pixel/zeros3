# LR622: A smaller trial cap survives a retained-root screen

The [LR621](../LR621/) early-stop rule can retain a different
historical base even when envelope regret is small. Price each
distinct selected base absent from that release's live inventory
as one standalone fast-DEFLATE stream. This is a closure proxy,
not compacted disk usage. [LoopDelta (ACM TOS 2025)](https://ranger.uta.edu/~jiang/publication/Journals/2025/ACM-ToS%28LoopDelta%29.pdf)
motivates checking read dependencies as well as encoded bytes.

| Updated-path family | Stock / 128-byte-capped trial count | Envelope increase | Retained-root proxy increase |
|---|---:|---:|---:|
| curl | 768 / 651 | 84 B | 226 B |
| nginx | 520 / 418 | 0 B | 0 B |
| zstd holdout | 288 / 255 | 0 B | 0 B |

The 128-byte envelope cap plus the earlier 5% condition avoids
252 of 1,576 trials (~16%) in this replay. Its largest single
envelope regret is 26 B. Root count stayed constant but some
root identities changed. With the looser 256-byte cap, retained
root proxy increased by about 3.4 kB across the tested windows.

These totals sum independent release windows and cannot be
treated as one retained store. No production policy: B7's
base-major warm verifier can perform work before a late stop
would see it, so trial counts do not prove elapsed savings.
A real follow-up would gate scheduling and measure packed,
pruned survivors and normal restore traffic.
