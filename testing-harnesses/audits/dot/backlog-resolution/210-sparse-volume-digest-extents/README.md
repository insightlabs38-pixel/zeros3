# 210: exact sparse volume digest via extent traversal

**Held broad selector.** Owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a, experiment/replay b3a5161dc8305eb696a3faa60b15dc99e1698d1f. Native VolumeDigest still hashes every logical byte with SHA-256. The candidate walks existing verified extents for strongly sparse volumes >=64MiB and data+overlay row upper bound <=1/8 logical blocks. It writes known holes/explicit-zero runs as repeated zero pages, and reads all data through the existing verified native path. No alternative digest, no change to map, no skipping verification.

Actual 1GiB+137 hole-only, 256MiB+137 explicit-zero/sparse/mixed/overlay and 32MiB dense source fixtures. Initial stock checks and two stock/candidate rotations with 3 repetitions per case (72 comparable reads). Independent full logical SHA oracle includes every byte including tail, native reopened/deep proof each. Median wall/allocated bytes:

| Mode | Stock ms | Candidate ms | Stock alloc MB | Candidate alloc MB |
|---|---:|---:|---:|---:|
| hole | 852.68 | 729.18 | 1.376 | 0.003 |
| zero | 188.12 | 184.45 | 1.169 | 0.005 |
| sparse | 191.08 | 212.57 | 2.341 | 2.234 |
| mixed | 237.41 | 234.76 | 6.126 | 10.855 |
| dense (unchanged path) | 61.01 | 63.12 | 6.045 | 5.616 |
| overlay | 188.13 | 211.28 | 1.190 | 1.116 |

Hole/zero-only substantial allocation reduction and some wall benefit; repeated single-data extents hurt sparse or overlay workloads and mixed calls allocate considerably more. Do not adopt broad selector. Narrow to zero-data candidates only while still traversing verified native map and ordinary read path for any data extent, with explicit-zero fragmented holdouts; preserve existing dense/mixed read path. SHA CPU remains unavoidable, no constant-time digest claim.

Reproduce with exact owner engine and supplied test, ordinary TestBacklogVolume210Digest with CLDR corpus. Exact native digest, producer identity and byte replay pass. Initial unused test import compile error preserved, corrected fixture thereafter. Held candidate has no race qualification.
