# LR279: small interval groups beat speculative whole decode on local workloads

92,160 exact native 4KiB output comparisons, unchanged MA556, two pins. Original window calls and alias share the exact code. Compared full body, a single covering interval, and exact union of only overlapping or adjacent spans. Sorting and output mapping charged. Counts below measure native calls/logical coverage, not physical compressed bytes.

| Genuine file and request geometry | Strong sampled choice | CPU relative to separate, both pins | Allocated bytes relative |
|---|---|---:|---:|
| 64 localized wide Gisette | cover or union, one ~36KiB interval | about 0.02× | about 0.02× |
| 64 localized Zstd HAR128 | cover or union, one interval | about 0.04× | about 0.06× |
| 64 localized narrow HAR16 | cover or union, one interval | 0.04–0.05× | about 0.08× |
| 32 spread wide Gisette | one cover, not unconstrained separate windows | 0.62–0.66× | 1.20× |
| 64 spread Zstd HAR128 | exact union, 49 reconstructed intervals | 0.74–0.80× | 0.79× |
| 128 spread Zstd HAR128 | bounded cover or whole | 0.72–0.74× | 0.75–0.76× |

Local batches strongly favor grouping over decoding the entire file. For spread wide/narrow inputs the cover can approach full body and crossover shifts: spread wide 32 already improved CPU but spent 20% more allocation; compare with budgets. Spread Zstd favored union at 64 rather than the whole response already ruled out by LR278; the full/cover crossover appears by the sampled 128 shape. Exact union observes byte coverage changes with actual overlap, not a fixed magic request count. This is an internal job on one immutable exact root in a warm local store, not multiple arbitrary HTTP requests, changing proofs or a WAN policy. Next compare a cheap geometry predictor to the oracle on holdout files; no default rule yet.

[Matched summary](summary.tsv), [full logs](receipts.log.gz.b64) (base64 then gzip), [preregistration](PLAN.md).
