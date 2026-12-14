# MA3187 · Stop copying the portable frame when nobody needs it

This standalone patch uses the exact DF95/96 owner at `e2a62797`
(engine `f116e8fe`). Non-portable snapshot reads still validate the
entire frame and paged tree, marshal the canonical JSON, compute matching
CRC32C and SHA-256, and refuse corruption. They skip the second payload
copy. Full portable reads and exports still return the original bytes.
The patch does not change storage formats, retention, or snapshots on
other branches.

The preceding MA3185 controlled study measured median 0.832× allocated
bytes vs stock (three of four pairs reduced), or 0.755× with identical
prealloc (all four). This qualifies the hash-only component, not the
preallocation or the live-index sharing work. No RSS or speed claim.

Validation: 14 normal and 14 race top-level groups passed, one scale test
skipped in each short lane. Signed legacy and paged results matched
with Unicode/escaped/missing names; golden delta and page-index bytes
matched, and the randomized page sweep passed. Linux amd64 and arm64
builds, exact no-fuzz reapplication and inverse. Stamped candidate
`5e2ae178d34615649e510ea66c05d0c7a8238a3d`. Pick independently of
MA3186; both update generated identities, so don't stack verbatim.
