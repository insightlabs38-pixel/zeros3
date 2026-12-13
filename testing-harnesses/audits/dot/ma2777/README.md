# MA2777: direct compact locator construction, one gate miss

The clean branchless candidate builds compact resident bounds
from the already validated section without a temporary dense
table. It retains exact row, fingerprint and checksum checks
and the dense fallback. All 108 replays, including 512 decoded
payload samples per run, matched; both pack and locator files
were unchanged.

The natural holdout uses 131,072 original 64-byte windows from
three libarchive releases (98,304 disk-run rows). It saved
20.5% of retained run-index bytes and 1.4% of open allocation,
with lookup CPU ratios 0.995–1.026. The two original fixtures
saved ~20% retained bytes and 1.8–2.8% open allocations.

The larger generated fixture's 30%-hit batch still failed its
preregistered CPU gate: 1.082× and nine of twelve losses even
with near-flat elapsed. The identical-owner placebo had 1.071×
and seven losses there. No broad recommendation or sealed patch.
Preserve the implementation and separate the batched lookup path
from the resident layout before another selection attempt.
