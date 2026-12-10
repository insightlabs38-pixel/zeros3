# MA834: OFS gain survives whole native Git representation construction
Compared two frozen binaries, stamped [MA829](../MA829/RESULT.md) vs stamped [MA833](../MA833/RESULT.md), using seven interleaved fresh-process pairs on each of two real histories, each in OFS and REF forms. Each fixture entered the engine through a fresh local manifest, used native Git representation construction and its production proof, then published the authority and read back identical bytes. Representation identities matched within each 14-run group.

| Workload | Paired CPU ratio | Wall ratio | Allocated bytes ratio | CPU wins |
|---|---:|---:|---:|---:|
| Git OFS | .762 | .852 | .455 | 6/7 |
| Libarchive OFS | .796 | .836 | .464 | 6/7 |
| Git REF | .951 | .971 | .971 | 5/7 |
| Libarchive REF | .963 | .968 | .988 | 5/7 |

The timed portion was construction only, not the initial write, later separate authority publication or range read. It includes flushing existing/local representation components and native verification. Extent receipts `descs=0` count root-local descriptors after construction, not all physical store bytes. Allocation metrics count allocation traffic, not peak heap or retained RSS. Results support the bounded patch on OFS; the small REF changes do not justify a general claim. Do not multiply by prior Resolve-only effects. [Full receipts](raw/all-receipts.txt) and [paired summary](raw/summary.txt).
