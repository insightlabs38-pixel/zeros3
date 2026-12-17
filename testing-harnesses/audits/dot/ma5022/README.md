# MA5022: locality patch also stops redundant automatic continuations

Real ext4 and exact signed archived process executables from MA4798
(pristine) and MA5014 (same producer as qualified MA5016). One signed
maintenance kick with a one-hour periodic interval. Observe for 3.45 s,
so additional passes in the window are continuations, not periodic work.

| Arm | Passes | Automatic follow-ups | Real pack-temp creations | Reported staging bytes |
|---|---:|---:|---:|---:|
| Stock locality, cap one | 4 | 3 | 4 | 29,291 |
| Candidate locality, cap one | 1 | 0 | 0 | 0 |
| Candidate locality, explicit 1 MiB stage | 4 | 3 | 4 | 29,291 |
| Candidate digest, cap one | 4 | 3 | 4 | 29,291 |
| Candidate locality, cap eight | 1 | 0 | 1 | 58,084 |

Stock still had another continuation queued at the end; the candidate
did not. Each cap-one arm kept all 12 pack IDs and 98,304 allocated
bytes unchanged. Roomy cap eight actually merged 12→5, to 94,208
allocated bytes. Signed reopening checked all 12 bodies per arm (60),
plus deep verification. Real staging events came from the hot store's
temporary directory with overflow checked. Not permanent disk savings,
not device writes, and not a whole-process CPU claim (MA5020 held it).
