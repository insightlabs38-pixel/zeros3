# MA3442: exact extent-aware quarantine in real owner repair
On a deliberately sparse 32 MiB old-tail image, quarantine allocated
12 KiB rather than 32 MiB while retaining the exact old-byte hash.
Warm owner-open median 12.13→1.88 ms, three pairs favorable. The
1 MiB sparse case also retained only 12 KiB but slowed in two
of three pairs; do not assume every sparse size benefits in time.
Dense and forced-no-SEEK cases retained full allocation and matched
the ordinary streamed path byte for byte.

Both normal/race verified recovered journal, objects, deep verify and
quarantine digests. Original descriptor position stayed unchanged;
unsupported extents left no temporary staged data. This is a native
ext4 storage result for a sparse recovery image, not universal
bytes-on-disk reduction. Price extent fragmentation before a default.
