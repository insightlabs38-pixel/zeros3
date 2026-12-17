# LR1168: preserve the portable identity without keeping its bytes

Wide snapshot show currently has three separate memory phases:
decoded entries, paged-to-portable verification, and outward JSON
encoding. Optimizing one doesn't establish a peak-memory win
for the others. MA4822 only dematerializes unused client fields;
MA4824 tests only outward server JSON emission.

On the current pinned code, paged snapshot read rebuilds the
portable descriptor, even when readSnapshot/readSnapshotStat
or catalog callers discard its bytes. SHA-256 compares the
whole portable frame, including prefix, typed JSON and CRC32C.
A hash-only view must not use page authentication as a substitute.
It must preserve the portable frame's exact payload length,
nil/empty distinction, lexical JSON shape and checksum, and
materialize the original frame for bundle/frame callers.

MA4826 prices exact length counting plus bounded re-encoding
before any engine refactor. If an extra pass costs too much,
look at collecting exact sizes during the existing paged
entry walk rather than weakening the hash or changing the
stored format. Escapes need a strict exact count or fallback;
a per-request full frame scratch pool may simply shift the
RAM cost into retention. Measure paged and legacy separately.
