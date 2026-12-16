# MA4464: signed native replay of real Parquet Bloom intervals
Regenerate only two pinned LR1074 files, not the completed query matrix.
Read actual Bloom offsets from the production Parquet metadata parser.
Require genuine structural representation ranges; signed full-filter,
header-size, and whole-object readback. Classify authenticated whole-frame
member demand from the stored recipe, not timed/fetched bytes. If coalesced
Bloom/index gaps amplify reads, size a producer-only split with validation
and compatibility rather than skipping full member authentication.
