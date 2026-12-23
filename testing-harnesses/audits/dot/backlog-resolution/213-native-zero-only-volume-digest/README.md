# 213: exact zero-data volume digest using verified extents

**Accepted independent native patch**, narrow successor to held broad 210. Exact owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, base engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a, candidate/replay dbcc5047c912be6dc4d25457d001bac9cad4f47b.

VolumeDigest still computes flat SHA-256 across every logical byte. For a large (>=64MiB) generation with root data count zero and no data row in its already verified overlay runs, walk native verified extents and hash zero pages directly. This is a conservative performance hint, not proof of content. Every data extent encountered still uses native verified ReadAt, any extent/order/proof error propagates, and old mixed/sparse-data/dense paths are unchanged. No new digest representation or shortened byte coverage.

Actual native 1GiB+137 hole digest, 256MiB+137 explicit zeros, fragmented-zero extents, sparse/mixed/overlay and dense 32MiB. 84 paired lanes (7 shapes ×3 repetitions ×2 interleaved invocations per engine); independent flat logical SHA verified for every run, reopened/deep. Data-containing paths retained stock path. On initial pair, zero-only wall varied; three fresh interleaved confirmation pairs on all three zero-only cases give medians:

| Workload | Stock ms | Candidate ms | Stock allocated B | Candidate allocated B |
|---|---:|---:|---:|---:|
| 1GiB hole +137 | 892.27 | 725.07 | 1,375,832 | 2,936 |
| 256MiB zero +137 | 196.90 | 165.98 | 1,169,168 | 4,472 |
| 256MiB fragmented zero +137 | 189.91 | 187.82 | 1,582,360 | 493,072 |

Allocation reductions 99.8%, 99.6%, 68.8% respectively. Confirmation hole/zero wall -18.7%/-15.7%, fragmented near parity; initial hole/zero medians were near parity with noise, so main robust result is allocation and no extra data-read work. The expensive per-byte SHA remains unavoidable. The broad 210 mixed-data path is not adopted. Two focused race shapes (zero and fragmented zero), all digest controls, producer identity and byte-exact replay pass. No strict retire-all or full-suite claim.

Reproduce with exact owner source and native.patch, provided fixture, real corpus via ZEROS3_LZRC131_ROOT. Ordinary TestBacklogVolume210Digest (fixture name retained), repeated zero/hole/fragmented confirmation and selected zero/fragmented-zero race runs. Raw exit markers retained.
