# MA3948: qualified one-allocation metadata key reconstruction

Clean from pristine DF108/109. Allocate each decoded key once into
owned bytes instead of cloning the prefix then growing for suffix.
Required length limits, reads, validation, comparisons, page/wire
format and hash paths are unchanged. Four tree shapes matched
complete stored object entries and key order; decoded entries
survived a recycled source frame and mutation of a different row.

Four ordinary and three race groups (including real checkpoint and
portable snapshot), one producer stamp, Linux amd64/arm64 and
forward/inverse byte parity. [LR950](../lr950/README.md) measured
1,538 → 1,164 cumulative allocation calls for a full in-memory walk
of the 377 real repository paths; little change for long-prefix
shapes. No physical scan speed claim. Separate frame reuse and a
real on-disk factorial are being tested separately.
