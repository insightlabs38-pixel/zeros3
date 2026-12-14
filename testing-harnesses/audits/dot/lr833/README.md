# LR833 · Choose exact early export dedup without periodic alias

[Do, Graefe and Naughton](https://arxiv.org/abs/2010.00152)
show that deduplication before a final merge can materially
reduce intermediate work when there are many repeats. They also
give reasons not to replace an already required sort blindly.
[Groß, ten Wolde and Boncz, CIDR 2025](https://vldb.org/cidrdb/papers/2025/p21-gro.pdf)
select factorization adaptively from observed join structure.
We test related sampling behavior in a single-process export
planner, not their join plan or their performance results.

Run `python3 model.py >result.json`. All 50 alternatives
(over 25 deterministic streams) matched the exact sorted
unique set. At 100k rows the periodic one-common-in-16 case
tricked a fixed stride into selecting a 65,536-entry map
while dropping almost no rows. Deterministic offset variation
rejected that case and retained selection on clustered
and early-shared lanes. Both rejected the moderately mixed lane. The latter selected lane still exhausted the map
when the suffix shifted to unique rows. Entirely unique
stayed flat on both. This is count and bound evidence only;
test the offset variation natively and measure selection cost.
