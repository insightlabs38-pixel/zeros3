# MA2023: operation-scoped verify cache admission
DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Experimental option on one Verify call; no process or store-wide
toggle. Ordinary verified scan, worker-owned packed handles, cache
fills and speculative read-ahead carry the no-evict hint. Temporary
read-answer contexts carry metadata only; existing verification,
normal admission and cache accounting are unchanged. No claim for
auxiliary authority paths not given this option.

| Signed fixture | Verify wire stock → scoped | Page writes | Post-verify hot wire |
| --- | ---: | ---: | ---: |
| Fits 4 MiB | 3.63 → 3.63 MB | 220 → 220 | 0 → 0 |
| Near 4 MiB | 9.71 → 6.86 MB | 589 → 253 | 0 → 0 |
| Overflows 2 MiB | 30.63 → 30.27 MB | 1,858 → 125 | 32,768 → 0 B |

All 18 paired full verifications and signed bytes exact on ext4.
Zero verification evictions in the scoped lanes vs 7/33 near/over cap.
Like MA2018, near-cap physical occupancy was one filesystem block
above the configured logical cap. This is not a fix for that gap.

Experiment code only; not a default. Next qualification uses real
release histories and a normal whole-object read after verification
to test admission independently of the maintenance path.
Copy the test and MA2018 explicit ext4 fixture into pinned package,
set `MA2023_EXT4`, apply generator and run
`go test -short -v -run '^TestMA2023VerifyDiskAdmissionAndHotDemand$' -count=1`.
