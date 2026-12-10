# LR406: data movement in byte-exact column replay

The research comparison is not Parquet query speed versus ZeroS3; this engine must reconstruct the producer’s actual bytes. Reviewed pertinent sections of six primary full texts:

- [Oasis, PVLDB 20](https://www.vldb.org/pvldb/vol20/p941-dann.pdf): stages page decode in the datapath and uses preallocated transfer buffers. The transferable question is how many copies and late stages are required, not whether to adopt an accelerator.
- [ZipFlow, PVLDB 19](https://www.vldb.org/pvldb/vol19/p3888-yeo.pdf): moves compressed data through constrained GPU data paths. This suggests measuring the real backing read and not attributing changes in resident copies to fewer reads.
- [L3, SIGMOD 2026](https://people.iiis.tsinghua.edu.cn/~huanchen/publications/L3-sigmod26.pdf): tile layout ties metadata and models to bounded work. Its learned representation is not directly byte preserving for Parquet producers.
- [The FastLanes File Format](https://ir.cwi.nl/pub/35881/35881.pdf): groups fixed-width work in vectors. Test the simpler zero-format-change analogue: fast contiguous transfers inside existing verified groups, retaining normal transitions.
- [AnyBlox](https://www.cs.cit.tum.de/fileadmin/w00cfj/dis/papers/anyblox.pdf) and [BtrBlocks](https://www.cs.cit.tum.de/fileadmin/w00cfj/dis/papers/btrblocks.pdf): decoding cost and type-specific selection matter. Self-decoding runtimes and new cascaded layouts introduce costs and are not needed to test this replay hypothesis.

## Native evidence

[MA1077](../MA1077/RESULT.md) found that eliminating parallel page copies alone had little impact on whole allocation. Group-wise fixed-width transfer in [MA1078](../MA1078/RESULT.md) preserved both bytes and fetch counts. On three of four shapes whole replay improved in most or all paired rounds, while isolated ranges remained mixed; the clearest controls are wide plain whole and native LZ4 whole. Hence qualify fixed-width transfer alone before adding any buffer ownership or scheduler change. Measure ownership opportunities against actual page/group overlap before adding a new cache layer.
