# MA388: Price shared read-only pack descriptors under known overlap

[RocksDB's table cache](https://github.com/meta/rocksdb/wiki/RocksDB-Tuning-Guide) treats the file-descriptor budget as process-wide rather than worker-local. Go [file methods](https://pkg.go.dev/os#File) allow concurrent use, and [positional reads](https://www.man7.org/linux/man-pages/man2/pread.2.html) do not share an offset. The prototype shares only exact local immutable raw file descriptors. It reuses ZeroS3's full native record/header/hash verifier and gives each worker its own proof bytes; it does not cache verify results or share mixed remote file state.

Use 512 records from each of ten verified native fixture packs in a balanced randomized stream. Compare a private eight-slot FIFO per worker (representing DF49's descriptor-policy shape, not executing the active DF49 source) against ten scoped shared descriptors opened on demand. At the barrier each worker holds eight logical pack reads complete before measurement, so the FD footprint measures real simultaneous residency. Six paired samples per arm, 2,048 continuing fully verified records per worker:

| Workers | Peak FDs private → shared | Steady opens private → shared | Wall median, private → shared |
|---:|---:|---:|---:|
| 1 | 8→10 | 398→2 | 2.69→1.13 ms |
| 8 | 64→10 | 3,227→2 | 13.14→5.43 ms |
| 32 | 256→10 | 13,150→2 | 46.44→23.42 ms |

Without an overlap barrier the private peak was much lower in this two-CPU runner; both versions and raw receipts are retained. Native and race modes pass. This is a warm, fixed ten-pack raw counterfactual with a deliberately broad working set. The shared arm has no eviction, retry, pack replacement, remote backend, FD-limit excursion or retirement integration. It is not a production recommendation. Next: verify explicit generation leases, cancellation, descriptor pressure and repeated compaction, and restrict use to well-defined positions on opened immutable packs.

Apply the ablation after MA382. MA388_PACKS is the pipe-separated ordered path list from evidence/pack-fixtures.txt. Run go test -v -count=2 -run '^TestMA388SharedRawDescriptors$' zeros3.go ma388_shared_pack_fds_test.go.
