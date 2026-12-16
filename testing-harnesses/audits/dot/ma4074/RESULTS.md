# MA4074: demotion no-op work is real, but preflight is not selected

Four rotated ordinary rounds. Exact plans, dry-run journal, formal
frame bytes/decoded output and 384 body geometries (215 positive) under ordinary and race
match. The replay includes mixed input with demotion disabled.

| Arm | Tensor allocated | Tensor median | Tensor elapsed wins | Mixed allocated |
|---|---:|---:|---:|---:|
| Stock | 1,016,719,476 B | 1.289 s | — | 144,856,336 B |
| No-change preflight | 945,372,696 B | 1.561 s | 0/4 | 142,813,984 B |
| Exact output count | 946,923,872 B | 1.266 s | 1/4 | 144,714,248 B |
| Count plus disabled-call elision | 942,969,876 B | 1.578 s | 0/4 | 142,797,416 B |

About 70 MB tensor allocations were avoidable, but none of the
preflights wins reliably on elapsed and two lost every tensor pair.
The mixed residual-only toggle was not a stable allocation win.
Hold this code as an experiment. MA4100 rebuilds the prefix only
after the first real conversion rather than running a separate
preflight; qualify by evidence, not by the size of this allocation delta.
