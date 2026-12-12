# LR651: exact reject guards and sampled target probes
DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Two ordered
bases from adjacent releases; five changed plain files each from
curl, nginx and zstd, three locality settings. Stock and five
alternatives in rotated rounds. All 270 framed options decoded to
the exact target; every exact guard preserved ops and frame bytes.

| Lane | Median paired matcher wall ratio | Pooled envelope ratio | Worst envelope change |
| --- | ---: | ---: | ---: |
| Near minimum-prefix guard | 1.023 | 1.0000 | +0% |
| Bucket minimum-prefix guard | 1.106 | 1.0000 | +0% |
| Both | 1.070 | 1.0000 | +0% |
| Half additional target probes | 0.921 | 1.0098 | +10.8% |
| Quarter additional target probes | 0.870 | 1.0356 | +30.1% |

Pooled bytes sum trial envelopes, not applied storage or planner regret.
At locality 128, half/quarter matcher medians were 0.814/0.748×, but
that does not erase the worst-case bytes. Neither guard nor sampling
qualifies a default. Index construction and envelope encoding excluded
from matcher time; not an optimizer end-to-end speed claim.

[Ddelta](https://www.sciencedirect.com/science/article/pii/S0166531614000790)
uses content-selected match points plus adjacent-region matching.
[Gdelta](https://dl.acm.org/doi/10.1145/3664817) samples the indexed
base positions. [Sonic (2026)](https://doi.org/10.3390/computers15090607)
uses approximate candidate discovery, a different stage. This test
only adds one or two bits to ZeroS3's target probe sampling without
changing its base table, so it is not a reproduction of any of them.

Generate variant tests from pinned zeros3.go, copy the two Go tests
into the package and set `LR631_CORPUS` to the verified release files:
`go test -short -v -run '^TestLR651SampleAndMinimumProbe$' -count=1`.
