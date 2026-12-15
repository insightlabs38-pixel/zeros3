# MA3858: one verified source extent helps clustered reads, not scatter
Exact ordinary/race across native CAR1, CAR2 and TAR, with short,
near-whole, sequential, roaming, clustered and scattered shapes.
A source retains at most one 256 KiB verified data buffer per base
for request-local reuse; no FD or locator persists. A new read
uses fresh locator state and verifies the declared length on reuse.

Cold 16 KiB clustered trace, 128 small reads:

| Family | Stock whole | Guard only | Guard + one extent |
|---|---:|---:|---:|
| CAR1 fetched | 2.148 MB | 4.728 MB | 0.037 MB |
| CAR2 fetched | 2.151 MB | 4.728 MB | 0.037 MB |
| TAR fetched | 3.886 MB | 0.655 MB | 0.005 MB |

CAR allocation on clustered reads still exceeded stock (10.7 MB
vs 7.0 MB), although fixture elapsed decreased. A scattered CAR
trace got no reduction from the slot and still fetched around
4.55–4.59 MB versus stock 2.15 MB; TAR improved from 14.54 to
10.27 MB versus stock 3.89 MB. Warm decoded reads remained zero
source fetch and dense stock paths unchanged. This is strong
locality-sensitive evidence, not a default rule or signed timing.
MA3878 tests aggregate occupancy; MA3882 tests the remaining tiny
CAR output-copy work without changing fetch or authentication.
