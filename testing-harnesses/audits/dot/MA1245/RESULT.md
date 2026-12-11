# MA1245: sparse manifest projection pays on ordinary cold offload

**Outcome: qualify a narrow guard on genuinely sparse binary live sets.** Both cohorts were ordinary ZeroS3 ingests, with pinned nginx and SQLite archives, actual cold tier move, and persisted locator runs reopened. Sparse added 14 large generated objects and 16 little objects; dense used 640 little objects. The new lookup and existing binary full walk produced the exact same kept-pack sets and complete dry-plan JSON. After applied offload on an authenticated localhost origin, physical source bytes were verified and all 12 signed archive ranges and both deep store checks matched.

| Cohort | Manifest / chunk digests | Persisted runs | Binary full → projection allocations (eight plans) | Median paired CPU |
|---|---:|---:|---:|---:|
| Sparse | 32 / 1,616 | 3 | 15.58 → 9.24 MB | 0.775× |
| Dense | 642 / 716 | 2 | 21.06 → 17.46 MB | 1.001× |

Sparse CPU and allocations improved in all five pairs. The dense result did not reliably improve time and [MA1240](../MA1240/RESULT.md)'s larger synthetic densest case increased file-backed allocation about fourfold. The proposed guard uses at most one manifest per 16 chunk digests and a small absolute lookup limit, keeping the existing full walk outside it. It is still a planning optimization; the measured times are neither upload times nor production throughput.
