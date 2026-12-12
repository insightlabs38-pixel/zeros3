# MA2018: verification may fill free persistent cache space
DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Follow-up to
MA2013: actual ext4 and signed local backend. Existing validation
does not change. Three rotated trials per fit/near-cap/overflow lane,
two exact prewarmed demand pages after a fresh reopen.

| Lane | Verify wire (stock → no eviction) | Disk page writes | Later hot wire |
| --- | ---: | ---: | ---: |
| Fits 4 MiB | 3.63 → 3.63 MB | 220 → 220 | 0 → 0 B |
| Near 4 MiB | 9.71 → 6.73 MB | 589 → 253 | 0 → 0 B |
| Overflows 2 MiB | 30.98 → 30.39 MB | 1,880 → 125 | 32,768 → 0 B |

Median execution metrics. No verification evictions in the candidate
vs 6 near-cap and 35 overflow in stock. Blocking all writes cost
more wire in all lanes. All 27 full checks and exact signed reads
passed. Near-cap candidate retained 4,198,400 ext4 bytes at the 4 MiB
configured limit (+one 4 KiB block); engine accounting is not an
exact filesystem-allocation cap. No claim of throughput or real
cloud cost from this loopback workload.

Test-only process switch; do not use as a shared-server setting.
A usable version must be scoped to this verification operation and
still permit independent foreground admission. For replay the included
fixture directly creates its working directory on verified ext4.
