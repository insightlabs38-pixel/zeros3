# F46 frozen spec (written before any held-out measurement)

Pin research/next acf2bf82 (DF125_COMPLETE, partially qualified; see STATE). Candidate: patches/ on that pin.
Host: 4 vCPU, 15 GiB, ext4 scratch, Go 1.27.5. One arm per process, arms interleaved, nothing else running.

## Arms (same workload, same generation sequence)
- vol:B:P:L  native volume (section 18): B-byte blocks, P blocks per page manifest, overlay bound L blocks (0 = eager pages).
- obj        current strongest one-object path: one object version per generation, full in-process ingest of the image
             (ingestStream + commitIngested, no HTTP; a real client would also read, chunk and hash the whole image).
- blk:4194304 RBD-style: 4 MiB block objects under one prefix, all-zero block = absent, one namespace snapshot per
             generation (captureSnapshotEntries + publishSnapshot, snapshot pages as the store does).
- qcow2[:cluster[:extl2]] qemu-img/qemu-io 8.2.2 external oracle: one image, internal snapshot per generation.
- rawcp      a sparse raw copy per generation (the naive file baseline).

## Workloads
Dev (tuning allowed): dev-go (ext4 1 GiB, Go 1.22->1.23->1.24 src, 20 debugfs batches), dev-sqlite (SQLite 4 KiB pages,
Go src 1.22->1.23 rows, 40 transactions), dev-rand4k (synthetic, 256 random 4 KiB writes x 30), dev-seq (synthetic,
8 MiB sequential x 30), dev-sparse (synthetic 16 GiB sparse, 64 writes x 8; metadata scaling only).
Held-out (fixed now, measured once with frozen arms): ho-cpy (ext4 512 MiB, CPython Lib 3.11.11->3.12.8->3.13.1,
10 batches each), ho-distro (ext4 1 GiB, Ubuntu noble release -> updates for 19 packages, one generation per package,
trees from code/mk_distro_trees.sh), ho-sqlite (SQLite, CPython Lib 3.12.8->3.13.1 rows, txn 40, 40 generations),
ho-rand4k (seed 4611, 30 gens), ho-entropy (seed 4612, incompressible, 20 gens).

## Metrics
Commit CPU and wall (total, p50, p95) per generation; import wall; physical allocated bytes at the end and settled
(offline gc + compact + repack -compression auto -recompress, identical for every ZeroS3 arm); 4 KiB random read
latency (head and oldest generation, cold = reopened store + dropped page cache + purged read caches, then warm);
reopen time; RSS high-water; exactness of every retained generation (ZeroS3 arms) or sampled generations (external)
against the independent SHA-256 the workload builder computed.

## Hypotheses and falsifiers
- H1 commit cost: vol commits cost >= 5x less CPU than obj on every workload, every generation exact. Falsified if not.
- H2 strong incumbent: against blk, vol must win commit CPU by >= 2x on small scattered writes (sqlite, rand4k) without
  losing settled bytes by more than 15% or cold read p50 by more than 2x; on ext4 batches parity (+-30%) is enough.
  If blk matches or beats vol on commit cost AND settled bytes everywhere, existing mechanisms suffice for bytes and
  the case for a typed root rests only on semantics (atomic generation, no S3 alias, typed lifecycle); say so.
- H3 overlay log: L > 0 cuts commit CPU on scattered small writes by >= 30% vs L = 0 at the same geometry, with cold
  read p95 at most +50% and settled bytes at most +10%. Falsified otherwise; no benefit expected on ext4 batches.
- H4 geometry: no universal block size; dev picks one default by the sum of normalized commit CPU, settled bytes and
  cold read p50 over dev workloads (each normalized to blk). The choice is recorded before held-out runs.
- H5 mature images: settled vol bytes below qcow2 (no compression, internal snapshots) on ext4 histories; rawcp grows
  with generations x allocated bytes.
- H6 exactness/lifecycle: 100% exact generations; verify -deep OK after settling; crash cuts leave the previous or the
  new generation exactly (focused tests).

## Noise rule
Three rounds per held-out workload, arm order rotated, plus one A/A repeat of vol per workload. A difference counts
only beyond max(10%, the A/A spread).

## Amendment before held-out (dev selection done, no held-out trace built yet)
- H4 dev selection (code/select_dev.py, raw/dev/selection.txt): default vol:4096:256:32768 (4 KiB blocks, 1 MiB pages,
  overlay bound 32768 blocks = 128 MiB). The root now names one map manifest of page tables (two-level), chosen on dev.
- Held-out arms: vol:4096:256:32768 (candidate), vol:4096:256:0 (eager pages, for H3), blk:4194304, blk:65536 (added:
  a block-object incumbent sized for small writes), qcow2, rawcp. obj is measured in round 0 only: on dev it was 34-80x
  above vol in commit CPU, far beyond any noise; three rounds would only cost time.
- A/A: the candidate arm runs twice in round 0.
