# MA1581: batch reads of contiguous persistent-cache slots

Read up to eight contiguous owned slots using one local read and a
pooled scratch buffer, then validate each existing slot trailer
and CRC and publish only pages that pass. Ordinary record and
block verification is unchanged. Three interleaved pairs on
real 64/16 KiB cold packs; 1,200 signed responses exact. Backing
GET counts, bytes, disk hits, and disk writes match in each arm.

| Frame size | Whole response CPU ratios | Whole allocation ratios |
|---|---|---|
| 64 KiB | .30 / .96 / .78 | .75 / .93 / 1.07 |
| 16 KiB | .91 / 1.04 / 1.06 | 1.02 / .82 / .99 |

The large 64 KiB ratio is an isolated slow baseline. The other
pairs give a 4–22% CPU reduction for that fixture, but do not
hold on 16 KiB. The extra copying and temporary pool are not
justified on this evidence; no default change. Exact page stats
show this tested local cache cost, not different remote retries
or a different set of byte ranges.
