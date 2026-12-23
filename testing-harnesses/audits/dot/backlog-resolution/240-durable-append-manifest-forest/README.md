# Durable append-manifest forest staging on the native storage medium

**Held substantial architecture successor 192**, exact native DF143 f668c49236441474132e17cf0bc7d65d3a42db9d engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a.

The previous path-copy reference forest had large modeled write reduction but no physical medium or byte-exact canonical manifest replay. This study uses actual native append continuation stable prefixes and actual native canonical manifest bytes for 129 commits per series, four native source-derived CLDR and ELF size lanes. Stage the full canonical manifest for each commit and all new path-copy nodes plus each encoded root separately in fresh native segment component sinks on ext4. The same per-append flush boundary and physical medium are used in both reference lanes. Alternate lane order. All historical roots are retained in a synced trusted side receipt, not a native GC-visible object. Each root and node is read through native durable CAS after closing/reopening both stores; rebuild the original manifest rows and metadata, use the existing native canonical serializer and verify the complete original manifest bytes and exact SHA for all 516 roots. Actual source stores reopen, whole body comparison and deep Verify pass.

| Family/size | Canonical writes bytes full/forest | Allocated file bytes full/forest (delta) | Stage wall ms full/forest |
|---|---:|---:|---:|
| CLDR 8MiB | 238869/119281 | 253952/139264 | 89.69/77.49 |
| CLDR 128MiB | 4713798/187962 | 4730880/208896 | 228.22/144.67 |
| ELF 8MiB | 507897/124121 | 524288/143360 | 135.02/99.67 |
| ELF 128MiB | 7640706/199278 | 7655424/217088 | 153.36/118.81 |

For 128MiB objects, actual retained file allocation in the reference medium drops 95.6–97.2% when all roots are kept, matching the logical write benefit with modest node/index overhead. The smaller lanes also benefit on this physical staging contract, but need comparison with inline native production manifests. Stage wall is an observational one-run rotated stage/flush measurement, excluding native append and path-copy encoding itself; neither production end-to-end speed nor the physical cost of native manifest GC is claimed. Both stage stores add three regular files. Durable replay touched 15572/25898 forest nodes on the two large lanes (all 129 manifests), so caching and direct seek rather than full replay are essential for native readers.

Related design sources: [Z-LFS, USENIX ATC 2025](https://www.usenix.org/system/files/atc25-hwang.pdf), immutable metadata tied to segment lifetime with separate delta logging; [RocksDB Partitioned Blob Direct Write, June 2026](https://rocksdb.org/blog/2026/06/20/blob-direct-write-partitioned-blob-files.html), generation and manifest registration boundary versus mere staged blob visibility. These support the design separation, not equivalence to ZeroS3's durability. Native integration must bind forest root to original canonical manifest identity, include every retained root in native graph/GC, use feature/version negotiation and complete staged-to-authoritative publication/recovery semantics. The side receipt and unrooted component stages in this experiment are not native ownership. Do not simply swap in a new wire format.

Reproduce exact owner with included reference codec/test, Go1.27 GOMAXPROCS=2, ZEROS3_BACKLOG_240_ROOT pointing to the two exact input files in fixture.sha256. Run TestBacklogManifest240Durable. No cumulative or native production changes.
