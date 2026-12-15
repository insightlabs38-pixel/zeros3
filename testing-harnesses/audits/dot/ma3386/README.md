# MA3386: test the DF104 byte-debt limit under multipart-only writes

The new consolidation check runs from object/history changes.
Multipart creation, part replacement and abort write the same
journal and can leave those overlays unchanged. Test ordinary
multipart-only traffic starting from a published generation.
Compare stock and a post-apply trigger using the exact same
debt policy, no extra sync on the request path. Verify retained
parts, aborted uploads, full replay, normal checkpoint reopen
and deep store validation. A deliberately small test floor does
not measure performance at the default 16 MiB.

## Verified result on DF104/105
At the 8 KiB laboratory floor, stock advanced no checkpoint
after multipart-only writes and kept a 121,649-byte suffix.
The post-apply trigger advanced in all six bursts and ended at
4,931 bytes (race: 121,653 vs 1,222). Active/aborted lists,
replacement part lengths, deep verification, full replay and
checkpoint-open matched. The absolute sizes are not measurements
at the production 16 MiB threshold; MA3392 tests that separately.
This is a trigger-coverage result, not another journaling policy.
