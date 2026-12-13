# MA2572: price preset cohorts in real ZeroS3 packs, not zlib output

LR752 gave inconsistent cross-release results, with a clear proxy
gain on CMake. Compare actual independent native compression, the
existing per-pack automatic context, prefix grouping, and
extension grouping. Only use public fixture contents; maintain
global SHA deduplication and bound each group by the same logical
pack budget before invoking the unmodified stagePack machinery.

Measure physical ext4 allocation, both actual dictionary copies,
pack count and codec admissions. Use the production proof to
reconstruct every staged record and compare every byte. The input
is a collection of 4 KiB file segments, not the original tar
archival storage or an S3 traffic trace. Do not claim a cold-read
latency win without actual object range/caching tests afterward.

All 16 real staging arms proved every record, including 7,596
changed CMake records and 5,465 changed curl records per arm.
Prefix grouping only won at the 8 MiB logical cap: CMake used
7,045,120 versus 7,163,904 allocated B (1.66% less), but went
from three to ten packs and about doubled stored context bytes.
Curl cut 49,152 B there (1.19%) while growing from two to ten
packs. At 2 MiB prefix grouping cost 40,960 B more on CMake and
65,536 B more on curl. Extension grouping created many extra
small packs and did not beat the corresponding global lanes by a
meaningful amount. Keep global as default. No grouping patch
picked without a stable physical read/pack-size tradeoff.
