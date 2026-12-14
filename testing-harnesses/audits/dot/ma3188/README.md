# MA3188 · Share live snapshot-session indexes after exact reproof

Owner: DF95/96 at `e2a62797`, engine `f116e8fe`. Experimental fixture:
29,126 distinct names from the authentic CMake 4.3.6 archive, pointing to
96 real stored manifests. Four independent signed sessions. Stock,
shared reproof and identical-stock reference used three fresh processes.
All 448 signed descriptor replies per process matched the fresh-read
oracle byte for byte, including absent-key replies. The hashes logged
across processes summarize the key/status schedule, not randomized IDs.

| Fresh process | Retained Go heap | Open allocations | Page reproofs |
|---|---:|---:|---:|
| Stock | 24.009 MB | 417.250 MB | 0 |
| Shared live index | 6.021 MB | 106.136 MB | 1,437 |
| Identical stock | 24.009 MB | 364.969 MB | 0 |

Only three opens reused a live index; each still hashed the descriptor
and reread all 479 exact page files. Open allocation includes forced-GC
measurement overhead. Signed timing measured lookup after open and
varied roughly 10× between stock processes; no speed or RSS claim.
All arms charged exactly 19,399,408 index bytes for their four tokens.

Focused and race checks exercised lost-page refusal, exact returned
bytes after restoring the page, shared immutable arrays and independent
expiry/close. No serving or on-disk change on the owner. MA3189 retests
with compact UUIDs and guarded anchor keys held fixed, additional real
namespaces, legacy/concurrent/distinct-ID controls and a separate
open-time measurement. Do not select from this single experiment.
