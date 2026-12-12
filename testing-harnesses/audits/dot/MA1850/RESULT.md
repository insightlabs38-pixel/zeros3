# MA1850: Qualify exact-group dictionary coverage

Standalone against DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`;
includes and supersedes the simple bitmap in MA1847. It uses the existing
rolling-hash table, classifies a bucket as mixed if two exact windows
differ, and uses one exact comparison before marking a homogeneous
bucket's positions. Mixed buckets compare each position as before.
Eligibility and final proof depend on exact bytes, not fingerprint
agreement. Record decode, stored digests, context joints and layout
remain unchanged; there is no second full grouping table.

Zero-fuzz exact reapplication and unchanged producer sums with one stamp.
Five focused tests, four race checks, Linux amd64 and arm64 builds.
Includes concurrent boundary/joint tests, exact mixed-bucket fallback,
native preset retention, and hot and cold refusal of contexts containing
deleted-only bytes.

The separate [MA1846](../MA1846/) and [MA1848](../MA1848/) measurements
support this candidate for repeated patterns without making a general
throughput or RSS claim. [MA1854](../MA1854/) did not justify retaining
extra decode scratch. No other branch was modified.
