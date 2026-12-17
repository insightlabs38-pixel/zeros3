# MA4576: bounded repair-body preallocation only where it helps

Standalone guarded reuse of the existing peer body reader on
successful declared 32 KiB–1 MiB responses. For twelve signed
295,056-byte fetches the ordinary combined server/client
allocation dropped 11.87 -> 7.45 MB. The equally sized chunked
control stayed about 11.87 MB, and 1.33 MB controls stayed about
53.28 MB, avoiding the regressions of the broad MA4566 trial.
Small replies stayed around 0.2 MB. Exact bytes and missing-object
behavior matched, with normal/race checks. No WAN or write-speed claim.

The entire successful response still has to hash to the journal's
digest before the caller sees it. All 12 existing DF120 groups
passed normal and race, including publication crash cuts,
interruption and independent authority closure. One clean stamp,
exact inverse and both Linux builds passed.
