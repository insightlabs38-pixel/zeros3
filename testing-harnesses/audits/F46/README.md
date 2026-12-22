# F46: typed generation roots, native sparse volumes, portable file views

**Verdict: adopt a typed sparse volume as its own root category (R1), not as S3 objects.** One exact substrate
serves both a mutable sparse byte volume and an immutable file projection, with S3 semantics untouched: volumes have
no S3 name, and a generation becomes an S3 object only by an explicit export that computes the full SHA-256 and MD5
once. On 5 frozen held-out workloads (121 generations, 3 rounds, all exact against independent SHA-256 digests) the
candidate cuts commit CPU 2.7x to 28x against the best block-object incumbent, and 100x or more against whole-image
objects, while also storing the fewest settled bytes. It is not ready to ship as is: commit CPU still grows with
volume size (see Limits), and graphMark falls back to a full scan while volumes exist.

Pin: research/next acf2bf82 (DF125_COMPLETE, partially qualified, see STATE.md). Frozen plan and hypotheses: FROZEN.md.

## Candidate (patches/01, 02 apply with `git apply` on the pin; folded into zeros3.go as section 18)
- Root: `volumes/<uuid>/<gen:016x>.zvr` (ZSV1, CRC32C), published by rename. It names one map manifest of page tables
  (1024 page rows per table chunk), page manifests (ordinary exact manifests, 1 MiB pages of 4 KiB blocks), and a
  bounded overlay log (log manifests plus overlay rows inline in the root, consolidated past 32768 blocks).
- Contract: absent block reads as zero; no backing-file reads. Shrink then expand never resurrects old bytes (floor).
  Durability point is Commit; a reader pins its generation. Commitment = SHA-256 over the root body (representation
  level, never claimed as an object SHA). Feature `volumes` fences older binaries; revert keeps it.
- GC/maintenance: volume roots are a reachability root category; liveManifestUUIDs/eachLiveManifest include them;
  verify -deep checks every root and page row. Snapshot file view: `SnapshotOpenFile` (ReaderAt) and
  `SnapshotExport` strict (refuses keys that are not portable files), catalog (opaque files plus
  `.zeros3/catalog.json` for exact restore), staged then renamed. CLI: `zeros3 volume ...`, `zeros3 snapshot export|cat`.

Tests (raw/tests): on the folded engine, 153 of the 155 neighbouring tests pass (snapshot, revert, feature,
reachability, graph, plus 10 TestF46*), 2 skip as on the pin, where the same 143 older tests pass. TestF46* pass in the
ZEROS3_G1_RETIRE_ALL=1 lane and 6 of them under -race. Only rgProducerSource changed; producer sums did not.

## Held-out results (raw/hold/summary.md; median of 3 rounds, candidate run 4 times, A/A spread <= 15%)
| workload (gens) | commit CPU ms: vol / eager pages / blk 64K / blk 4M / obj / qcow2 | settled MB: vol / eager / blk64K / blk4M / obj |
|---|---|---|
| CPython Lib ext4 (21) | 422 / 1051 / 1154 / 2963 / 44120 / 850 | 31.3 / 32.2 / 37.6 / 36.6 / 38.3 |
| Ubuntu packages ext4 (20) | 420 / 1082 / 1288 / 3382 / 82416 / 850 | 84.7 / 85.8 / 106.8 / 90.9 / 93.4 |
| SQLite file (28) | 469 / 4652 / 4216 / 8996 / 61854 / 3750 | 38.9 / 49.4 / 118.2 / 172.8 / 176.1 |
| random 4 KiB (31) | 242 / 21157 / 6681 / 112698 / 159426 / 4219 | 22.5 / 27.7 / 57.9 / 60.9 / 77.9 |
| high-entropy control (21) | 154 / 14420 / 4048 / 81231 / 101179 / 2250 | 21.8 / 25.0 / 39.7 / 46.4 / 56.3 |

qcow2 (qemu-img internal snapshots, not settled) ends at 149 to 504 MB; even unsettled vol ends lower everywhere.
Cold 4 KiB read p95 stays within 0.11 to 0.30 ms for all ZeroS3 arms (vol at most 0.24). Hypotheses H1, H2, H3, H5, H6 hold; H4 picked
4 KiB/1 MiB/32768 on dev (raw/dev/selection.txt). Every settled store passed verify -deep; reopen stays under 40 ms.

## Scaling and file views
- 4/16/64 GiB (raw/scale): stored bytes per 4 KiB commit stay flat for vol (9 to 133 KB) while the block-object
  snapshot grows with size (0.27, 1.07, 4.28 MB). Commit CPU does not stay flat: eager pages 11, 28, 85 to 93 ms; the
  profile (raw/scale/profile-64gib-vol0-commits.txt) shows the whole page map re-encoded and rehashed and every page
  row revalidated per commit. With overlay bound 32768 the root grows to 124 KB per commit; bound 4096 keeps it at 1.3 KB.
- File view (raw/view/summary.md, Linux netfilter 977 files, CPython Lib 2294, Go 1.24 src 14123): strict export
  refuses the 12 real case-collision pairs in netfilter (24 keys) and names them; catalog export keeps them as opaque
  files. Native export costs the same as a verified get-and-write per file (0.4, 1.2, 5.0 s) and about 10x tar -x,
  which neither verifies nor fsyncs. Bundle: 3, 12, 39 MiB.
- Cross-modal sharing: an ext4 image as one CDC object shares 1.6, 6.1, 26.6 MiB with the same tree's objects; the
  same image as a 4 KiB-block volume shares 24 to 36 KiB. Fixed 4 KiB blocks never equal CDC chunks, and ext4 pads
  file tails, so converting charge between the two forms gives no benefit; the null result is structural.

## Rejected
Whole image per generation as an object (100x CPU), one flat page list per root (root O(volume)), 64 KiB blocks
(read-modify-write on 4 KiB writes), eager page rewrite without a log (10x to 90x CPU on scattered writes), block
objects under namespace snapshots (snapshot cost O(keys) per commit).

## Adoption plan
- R1: land section 18 behind the `volumes` feature after fixing commit cost: root names table chunks directly with a
  commitment over table digests (no exact map SHA), only dirty tables re-encoded, only changed pages validated,
  overlay rows in a bounded log index chunk. Gate: 64 GiB commit CPU within 2x of 4 GiB.
- R2: make graphMark and the online incremental graph volume-aware; then queryChunkRootMembership and
  authSimilarityFence. R4: add volume generations to bundles and replication as typed records.
- Requirements for R3/R5/R6: R3 needs a bounded table cache and RSS budget for import staging; R5 needs Unicode
  normalization profiles beyond ASCII case folding; R6 (any S3-visible volume path) needs a client contract that never
  presents the commitment as an object SHA-256.
- Falsifiers: commit CPU or root bytes growing with size after R1; any inexact generation; verify -deep missing a
  corrupt page row; a crash cut leaving neither the old nor the new generation.

## Limits
Single host, one disk, no guest or kernel I/O (workloads are images built in scratch). qemu-io timings include process
start. Import staging dominates RSS (vol 30 to 190 MB vs blk 30 to 66 MB). Name checks fold ASCII case only.
