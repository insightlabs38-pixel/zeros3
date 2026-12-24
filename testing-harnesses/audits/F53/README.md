# F53: hardware-aware storage execution and emerging media

**Verdict.** On this host every byte path is bound by hashing at the primitive floor, and the medium question that matters
is what a check reads. Two native patches: **0002** makes `zeros3 scrub` and the online check of a protected store read
sealed packs from the disk with O_DIRECT (the pin reads 0 device bytes for a cached store, so its "physical" scrub proves
RAM); **0001** codes and decodes protection sets with word-parallel GF(2^8) kernels (byte-identical sets and packs, 2-3x
kernels, modest end to end). The FDP/ZNS placement model and the primitive matrix are evidence-backed negatives.

Pin `research/next` d1a28c22c (DF164-DF167 integrated; engine ca04c184; fast and authority gates pass on 5eca37281, DF167
raw/gate.txt). Host: Intel Xeon 2.1 GHz (SHA-NI, AES-NI, AVX-512), 4 vCPU, 15 GiB, ext4 on a virtio disk the guest sees as
rotational, mounted `nobarrier,discard` (so fsync and flush timings here say nothing about real media), Go 1.27.5.
Dev: 8 Go release trees, 337 MB of DEFLATE packs. Held-out (FROZEN.md, written first): npm typescript x10 and esbuild x7,
29.7 MB recompressed and 302.6 MB raw (H-raw, amended before measuring). ABBA x3 against the pin and a byte-identical A/A copy.

## Cost map (raw/dev/prim-1MiB.jsonl, io-matrix.jsonl; GODEBUG cpu.* masks model older CPUs on this host)
| per byte, warm 1 MiB | MB/s | masked |
|---|---|---|
| SHA-256 (SHA-NI) | 1388 | 363 no SHA-NI, 226 no AVX2 |
| MD5 (S3 ETag) | 631 | 631: on SHA-NI hosts it costs 2.2 SHA passes |
| staged GMAC tag (stagedTagOf) | 10085 | **110** without AES-NI/PCLMUL: then 3.3x a software SHA pass |
| XORBytes / protDouble / protMulAdd (16j) | 16769 / 3542 / 1017 | - |

F35's serving profile (SHA 43%, MD5 21%, syscalls 20%) shows no locator or layout term worth vectorizing. Device: a
cached file scans at 6.4 GB/s with **0 device bytes**; cold buffered 1.6-2.0 GB/s; O_DIRECT 4 MiB requests 3.0 GB/s with a
fifth of the CPU and no page-cache growth; QD4 adds 40-50% (it is a host-cached virtual disk, not physical flash).

## 0002: scrub and the online check read the medium
`openPackMedium`: O_DIRECT descriptor, three least-recently-used 4 MiB windows of anonymous mapping (page-aligned without
`unsafe`, reused across files), one open for layout and scan. Falls back to buffered reads where the open or a read is refused
(fcntl drops O_DIRECT); scrub reports `cached_pack_bytes`. Remote bodies are never read this way. Used by `scrub` and
`protPackSound` (online 21-day check, `protect check`). Verify, repair and serving are unchanged.

| (medians of 6) | dev warm | dev cold | H-raw warm | H-raw cold | H warm |
|---|---|---|---|---|---|
| device MB read, pin / cand | 0 / 344.6 | 337.2 / 344.6 | 0 / 303.3 | 302.7 / 303.3 | 0 / 30.3 |
| page-cache growth, pin / cand | 0 / 0 | **329 / 0** | 0 / 0 | **296 / 0** | 0 / 0 |
| wall s, pin / cand (A/A) | 1.31 / 1.39 (1.30) | 1.43 / 1.42 | 0.114 / **0.173** | 0.178 / 0.174 | 0.32 / 0.36 |
| CPU s, pin / cand | 4.57 / 4.68 | 4.76 / 4.73 | 0.35 / 0.39 | 0.40 / 0.39 | 0.92 / 0.99 |

Damaged copies (every third pack, three flips each): reports identical to the pin's on dev, H and H-raw (one worker;
with four, the 256 issues a report lists vary in the pin too). Frozen bars: proof and cache **met**; cost (+10%) **missed
warm**: the candidate does the device reads the pin skips, unoverlapped (H-raw +52% wall, +12% CPU); against the pin's cold
scan, which reads the same bytes, it is equal. Peak RSS +35-55 MB (12 reusable windows). First version read 2.35x the pack
bytes (one window thrashed by index and dictionary reads); three windows and a shared open brought it to 1.02x.

## 0001: protection-set GF kernels
`protFoldPow` folds 2^i*parity + column in one word pass (i <= 3 stays in the byte); `protMulAddRows` decodes by Horner over
coefficient bits (doublings shared, XORs by `subtle.XORBytes`, 4 KiB blocks); the decoder inverse is cached per column set.
Set files of every `protect sync` and every rebuilt pack are **byte-identical** to the pin's (all cells). Kernels: decode
2.0x (k=16), 3.0x (k=8); folds 1.5-2.6x. CPU, H-raw (A/A within 1%): encode m=4 **-14%**, m=2 +1% (no claim); repair stage
without its deep verify, 18 domains (k=16) **-18%**, 8 domains -14%; whole local repair -8%. Dev: -8%, 0%, -6%, -1%.
Dev repair runs exposed a defect of the first candidate (columns shorter than the row panicked); fixed, and the test now
catches it. Value is modest: default m=2 encodes are hashing-bound; most repair time is proofs and the closing verify.

## Rejected or modelled (evidence)
- **FDP/ZNS placement (X1)**: real 24-epoch lifecycle trace (raw/x1), flash model `code/x1_model.py`. Whole immutable packs
  plus discard keep device WA at 1.00-1.03 while a device has hundreds of reclaim units (one store, RU <= 19 MiB; 16
  stores, RU <= 297 MiB); with 18 RUs it reaches 1.26. Engine-known handles (ingest/maintenance/metadata) are never better
  than one stream (1.31 vs 1.26; 1.03 vs 1.026; 1.12 vs 1.11 at 95% fill); only an oracle of real lifetimes helps
  (1.09, 1.00, 1.00). ZNS without zone-aware repack fills the device. No labels adopted.
- Vectorized locator, CDC or LZ helpers: no profile share here; assembly or GOEXPERIMENT SIMD not used (B0: stdlib XORBytes
  already carries parity). MD5 and SHA passes are contractual and at their hardware floor.
- Staged GMAC tags assume AES/PCLMUL hardware (110 MB/s without): a portability hazard, unmeasured on real ARM/old x86.
- Energy: no valid meter in this VM; not reported.

## Path
0002 for a DF: apply to the current tree, regenerate the source map and producer digest (combined with 0001 only those
generated lines conflict; tested), gates, and decide whether `verify -deep` should share it. Next: overlap direct reads with
hashing (a read-ahead window) to remove the warm wall cost. 0001 is low risk, optional. Replay: STATE.md.
Read-only comparisons: Astra (GET serving, no overlap), F35 (write path), DF141/DF156/DF157 (sets and online repair).
