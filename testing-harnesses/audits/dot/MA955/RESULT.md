# MA955: fresh-process control isolates the Git window route

Eight counterbalanced pairs per family and source, each invocation starting a fresh process, with exactly the MA952 binaries and release packs. All 64 complete native reconstructions and representation IDs agree. Explicit files made exactly the same number of underlying reads and returned exactly the same bytes. Candidate/baseline ratios:

| Family | Source | CPU | Wall | Allocated bytes | Allocations | All CPU ratios |
|---|---|---:|---:|---:|---:|---|
| git | manifest | 0.782 | 0.759 | 0.965 | 0.976 | 1.328, 1.212, 0.865, 0.604, 0.502, 1.064, 0.550, 0.700 |
| git | explicit-file | 0.870 | 0.880 | 1.000 | 1.000 | 0.524, 0.590, 1.852, 0.630, 1.016, 0.725, 1.504, 1.446 |
| libarchive | manifest | 0.861 | 0.852 | 1.044 | 0.989 | 0.900, 0.282, 0.879, 0.842, 0.896, 0.783, 0.930, 0.755 |
| libarchive | explicit-file | 1.039 | 1.034 | 1.000 | 1.000 | 0.989, 1.040, 1.042, 2.592, 2.076, 1.039, 0.608, 0.926 |

The roughly 47% explicit-file CPU regression from the combined-process experiment did not reproduce as a consistent effect after isolation; the explicit paths have identical read geometry and essentially identical allocations. The manifest route used 22% less median CPU on Git and 14% less on libarchive. Git still lost in three of eight pairs, and libarchive allocated 4.4% more bytes. Retain the exact MA948 patch as a selective candidate, not a default.