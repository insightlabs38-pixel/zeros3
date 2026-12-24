# F55: virtual machine disk image and application histories

**Verdict.** The block-level reuse of evolving images already lives in DF148's volumes; what was missing is getting real
image files into them and back out exactly. Two native patches: **0001** reads QCOW2 (and raw) files in place as a new
volume or as a volume's next generation (`volume import -format qcow2 [-into UUID [-expect GEN]]`; overlays keep the
head), and **0002** stores a ~0.04% recipe beside it that rebuilds the original QCOW2 file byte for byte through an exact
emulation of QEMU's zlib. Held-out releases are captured 20-37% faster with 7x fewer bytes written and the same settled size;
keeping every image file exactly costs 1.9-2.1x less than keeping the files as objects. Raw-image capture of in-place
application changes is 32-57% faster than the pin's whole-image write but still reads every data block (the frozen 2x
bar was missed on held-out); QCOW2 overlays (0.5 s for 8 steps) avoid that.

Pin `research/next` d1a28c22c (engine ca04c184, gates pass per DF167). Candidate = patches/0001+0002 (engine 3231432d).
4 vCPU, 15 GiB, ext4 on virtio, Go 1.27.5; qemu-img 8.2.2 as oracle only. Frozen before held-out: FROZEN.md, 88a2e40f6.

## The gap (dev cost map, raw/dev; code/qcow2.py, blkcensus.py, clcompare.py)
Ubuntu cloud images are rebuilt from scratch each release (zlib QCOW2, 64 KiB clusters, ~90% of data compressed).
Between consecutive 24.04 releases 65-80% of guest clusters are new, but only 13-39% of 4 KiB blocks: files move. So
the image *files* barely share (CDC finds 23-47% of compressed bytes again; `authority optimize -canonical
-compiled-transforms` found nothing), while the *disks* share through DF148's block-aligned extents (4 releases: 348 MB
as volume generations, 668-698 MB as objects). The pin gets there only through a staged `qemu-img convert` per image
(570 MB written, a new volume each) or a full-raw `volume write`, and cannot give the published image file back.

## 0001: images in place (section 16z, `VolumeImportImage`; docs/OPERATIONS.md)
QCOW2 v2/v3, zlib and zstd clusters, zero clusters; clusters read where the file keeps them, inflated by 4 workers, 16 MiB
at a time. Unallocated clusters: holes (new volume), discards (`-into`), the head's bytes (an overlay, which must name its
base generation with `-expect`). Refused before anything commits: encryption, dirty/corrupt flags, external data, extended
L2, unknown incompatible bits, any table or cluster outside the file; the format is never guessed. The writer now drops
extents it already maps (rows, not bytes), so an identical image adds no generation.

Release series, later releases summed, medians of rounds (dev 2, held-out 3; A/A = pin run again):

| wall s / CPU s / MB written | pin-new (A/A) | cand-new | cand-into | +recipe (0002) | settled MB pin / into |
|---|---|---|---|---|---|
| dev 24.04 amd64, 3 later | 9.15 (8.03) / 16.9 / 2101 | **6.05** / 16.5 / 393 | 7.52 / 16.5 / 392 | 23.0 / 78.5 / 392 | 348 / 346 |
| H1 22.04 amd64, 3 later | 14.53 (13.38) / 27.6 / 3165 | **9.20** / 25.5 / 434 | 10.21 / 25.5 / 433 | 37.2 / 127 / 434 | 369 / 371 |
| H2 24.04 arm64, 2 later | 5.90 (6.05) / 11.1 / 1288 | **4.39** / 11.8 / 176 | 4.70 / 11.8 / 176 | 15.5 / 52.7 / 176 | 235 / 232 |

First image: 3.5-5.7 s for the pin, 2.6-3.9 for the candidate. Every generation's SHA-256 equals qemu-img's raw image.
CPU is equal (Go inflate costs what qemu-img's threads do); peak RSS 147-221 MB against 108-148 (round 1). Warm 4 KiB
reads: p50 10-12 us, p95 63-70 us in every arm (raw/dev/reads.txt). `-into` is 0.3-1.5 s slower than a new volume: it
compares blocks with the head, and gives one lineage of generations.

## 0002: the image file back, exactly (`volume import ... -bucket B -key K`; `volume export -bucket B -key K -out F`)
A recipe object holds the file's metadata and gaps literally and its clusters as references to the generation.
`zlibDeflater` emulates zlib's deflate_slow (hash chains, lazy matching, window slides and zlib's own uninitialized-
window reads, block cuts at 32767 symbols, `_tr_flush_block` through the engine's existing exact tree builder): all
32,237 compressed clusters of the dev images and 12 golden vectors from system zlib 1.3 are reproduced bit for bit. A
cluster it does not reproduce stays literal; a rebuild is kept only if its SHA-256 is the recorded one.

| | recipe per image | literal kept | rebuild wall / CPU | keep every file exactly: volume + recipes vs objects |
|---|---|---|---|---|
| dev (4) | 89-96 KB of 243-260 MB | 0 clusters | 7.0 s / 24 s | 348.8 MB vs 668-698 (exploratory) |
| H1 (4) | 143 KB of 293 MB | 0 | 10.4 s / 37 s | **369.3 vs 794.3 MB: 2.15x** |
| H2 (3) | 96 KB of 210 MB | 0 | 6.8 s / 23 s | **232.6 vs 447.1 MB: 1.92x** (frozen bar 2x: missed) |

All 29 rebuilds have the published SHA-256. Cost: emulation at ~27 MiB/s per core over every compressed cluster, on
import (+5-9 s wall, +21-34 CPU-s per image) and on rebuild. Disk and file kept the pin's way: 1163 MB on H1, not 369.

## Application-state histories (code/e2_appstate.py, e2_capture.py)
In-place guest changes without mounting: SQLite pages written over the file's own blocks, a log appended in a
preallocated file, files written and removed through debugfs every second step; a fork; three dense steps of 4096 random
4 KiB writes (no reuse). Raws and QCOW2 overlays (qemu-img safe rebase; `convert -B` writes the whole disk).

| app (8 steps) / fork (3) / dense (3): wall s, MB added | pin-write (A/A) | cand-raw | cand-ovl | pin-new | settled MB, same order |
|---|---|---|---|---|---|
| dev 24.04 base, 2 rounds | 34.7 (36.5), 21.2 / 13.4, 4.8 / 15.6, 55 | **14.9**, 21.7 / 5.6, 4.5 / 6.2, 54 | **0.4**, 22.8 / 0.1, 5.3 / 1.8, 60 | 10.4, 25.8 / 3.9, 5.9 / 4.9, 133 | 322 / 322 / 324 / 345 |
| H3 22.04 base, 3 rounds | 31.9 (33.2), 26.5 / 11.6, 13.0 / 13.0, 57 | **21.8**, 26.1 / 8.4, 12.7 / 8.2, 55 | **0.5**, 27.0 / 0.2, 13.0 / 2.2, 65 | 17.3, 30.2 / 6.4, 14.4 / 8.4, 186 | 366 / 365 / 372 / 416 |

H3 CPU, app steps: pin-write 32.6 s, cand-raw 19.4, cand-ovl 0.7. Overlay chain 1496 / 1804 MB, sparse raw copies
10.6 / 15.2 GB. Every generation equals the builder's SHA-256; a whole read of the last takes 3.2-4.2 s in every arm.
Dense steps add their 16.8 MB plus maps (no false sharing; overlays +15%). A first H3 run near a full host disk is kept
(raw/ho/e2-h3-run1.jsonl: same ranking, cand-raw 19.7 against 28.7).

## Claims (FROZEN.md)
- C1 met: held-out wall vs pin / A/A: new -37/-31% (H1), -26/-27% (H2); into -30/-24%, -20/-22%; written -86%.
- C2 met: settled within 1.3% (H1 +0.6%, H2 -1.3%, dev -0.6%). C5 met: no false sharing; every generation exact.
- C3: recipes 0.04-0.05% of the file, every rebuild exact; storage 2.15x (H1) met, **1.92x (H2) missed** the 2x bar.
- C4 **missed**: cand-raw is 0.66-0.68x pin-write's wall on H3 (dev 0.43x); bytes added within 2%; cand-ovl met.

## Rejected and compared (evidence)
- **Generic exact-DEFLATE IR** (engine repIR predictor): 3.5% residual, 13 of 400 not reproduced by the lab harness,
  2 MB/s encode, 8 MB/s decode (code/zeros3_f55irlab_test.go.txt); the emulation: 0 bytes, 27 MiB/s (IDEAS 2).
- **QCOW2 cluster identity** (Z3-26's native pieces): 64 KiB clusters share 20-35% between releases where 4 KiB blocks
  share 61-87% (raw/dev clcompare/blkcensus); volume extents already capture the latter.
- **qemu-img convert -B** writes the whole disk (695-712 MB per step); safe rebase (0.7-10 MB) is the comparator.

## Limits
- One VM, warm cache, one disk; dev E1 round 1 overlapped a compile (held-out ran alone). Later E1 rounds' RSS is
  inflated by the driver (fixed in code); round-1 values are reported.
- A recipe names a generation and does not hold it: once that generation is deleted it cannot rebuild (tested); it is
  an ordinary object, not served as the image (IDEAS 1). zstd QCOW2 imports exactly (fixture test, and a zstd
  conversion of the H2 image), but its clusters stay literal in recipes.
- An overlay's base is the operator's word (`-expect`; the backing name is not read). Offline CLI only, like `volume
  import`: no server route, internal snapshots not imported, no booted guest.

## Implementation path
Integrate 0001 and 0002 in a DF batch: regenerate `rgProducerSource` and the source map (raw/derived-data.diff), run
the gates. 0001 alone is useful; 0002 needs 0001. No format, feature or dependency is added. Tests: raw/tests.txt.
Files: FROZEN.md, STATE.md, IDEAS.md, patches/, code/ (harness, lab tests as .txt), raw/. Images come from
cloud-images.ubuntu.com (raw/*/images*.sha256); app histories are rebuilt by code/e2_appstate.py (manifests in raw/).
