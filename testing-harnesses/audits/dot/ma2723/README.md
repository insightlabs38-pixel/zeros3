# MA2723: Reserve the final consolidation list by tier

Count every small live pack, including those already selected. For
qualifying tiers, reserve only positions for new selections, then
fill final rows directly in tier order and original inventory order.
This removes MA2720's position vectors and output growth in the
wide case. Final order, chosen membership and all report fields
match the incumbent and the index variant.

Five focused and five race groups passed, including the original
small-pack merge and bounded repack/reopen tests. Dedicated physical
hot/warm and paired no-small-control runs are separate follow-ups.

| 32,768-pack fixture | Stock → indices → direct allocated | Isolated median |
|---|---:|---:|
| Three tiers, many small packs | 52.96 → 26.26 → 5.94 MB | 21.29 → 12.71 → 2.26 ms |
| Many already chosen | 22.82 → 11.61 → 10.11 MB | 12.35 → 5.85 → 4.90 ms |
| No tier reaches the count | 28.19 → 1.49 → 0.34 MB | 12.42 → 1.25 → 0.13 ms |

Four in-process medians. On the all-large control, direct used less
memory (0.344 versus 0.421 MB), but two large timing outliers make
the result unclear; the other two runs were faster than either
incumbent's median. Do not select a default from that noisy row.
These are selector measurements, not whole repack throughput.

Code-only on MA2709 `181564091a87c519b101d643ddbbba4376b92c61`;
result blob `526c5083f7502ee153f2ba24755ddca8e7b2a5af`.

## Independent-process and on-disk follow-up

The nine counterbalanced blocks resolved the all-large control:
direct allocation took 0.374× elapsed and 0.437× process CPU versus
stock, both lower in every pair. On the dense three-tier fixture the
ratios were 0.122× elapsed and 0.113× CPU, also lower in all nine pairs.
The index variant lies between stock and direct on both fixtures.
These are still selection-stage timings.

A real 32-hot/9-warm source-pack normal and race checkout chose the
same hot packs as the stock oracle, merged them into one, kept all
nine warm packs, and returned all 82 surviving records on reopen.
Prefer direct output over the index shortlist in the next composite.
