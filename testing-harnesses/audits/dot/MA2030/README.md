# MA2030: descriptor-based space gate in real disk cache puts
Pinned DF80/DF81. Six rotated pairs, each 2,048 page writes, at
normal and deeper cache paths. All file SHA-256s identical, same
accounting/writes, checked after reopen with exact sampled pages.
Direct write-wave CPU median 32.57→28.23 ms, wall 25.48→21.75 ms.
All six pairs moved in the same direction. This is not signed GET
or end-to-end verify throughput. Path-based fallback and the
current floor formula remain; no sampled/stale free-space value.
MA2034 qualifies the clean variant separately.
