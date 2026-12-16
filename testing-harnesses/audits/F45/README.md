# F45: scientific multidimensional array and container storage

Pin: research/next 19eb389ce (DF114_COMPLETE). Plan frozen in FROZEN.md at 58638a9dc before any held-out byte or
scored run. Labels: **measured** (lab run on this machine), **dev** (measured before the freeze, exploration),
**post-freeze** (measured after the freeze, outside the frozen plan), **inferred** (reasoned from code, not run).

## Verdict

1. **Keep scientific containers on the current raw CDC path.** Under production economics the exact container
   prototype adopted nothing on any of 14 families (measured). Its gain needs a planner without the rewrite charge
   and is then 11% on a level-1 file, 2.2% on the dev VIIRS granules and 0 on both held-out families.
2. **Do not ship the exact zlib re-encoder (zlepage).** It is exact (every unit reproduced or refused, every read
   byte-identical), but a 4 KiB read of an adopted file is 15 to 73 times slower, the optimizer spends 7 to 300 times
   the CPU and up to 2.1 GB RSS, and the held-out gain is zero. It stays a research path (patch 02).
3. **Land patch 01 (decoded canonical streams into compressed packs).** The pin writes a decoded canonical stream as
   raw loose 256 KiB files, and online maintenance never packs a loose file larger than its block slack, so an
   adopted stream sits raw until an offline compact: 371 MB online for 41 MB compacted (dev, v-l1). With patch 01 the
   online state equals the compacted one on every family (measured). This is a production defect on the pin's own
   canonical/splice path, not specific to scientific data.

## Ranked assessment

| rank | option | result | recommendation |
|---|---|---|---|
| 1 | patch 01: canonMaterialize writes compressed hot packs | online = compacted allocation in every adopting arm; dev 371 MB to 41 MB; reads exact | next DF scope |
| 2 | current raw CDC storage of HDF5/NetCDF4/Zarr | baseline; CDC shares appended prefixes (v-append 85.7 MB to 37.1 MB) | keep |
| 3 | zlepage exact re-encode splice (patch 02) | 100% exact; held-out 0%; dev 2.2% / 11% only without the rewrite charge; reads 15-73x slower | research only |
| 4 | value-level transforms (shuffle, Lorenzo, temporal deltas, zfp/fpzip) | ceilings only; shuffle+zstd-19 sits 18% under stored VIIRS bytes, not reachable byte-exact in standard-library Go | out of production scope |
| 5 | rewrite-charge ablation (MigrationWeight 1e-9) | needed for any adoption here; not a production setting | note for planner work |

## Corpus (Part A)

All authentic or generated from authentic values by trusted lab writers (h5py/netCDF4/zarr in a venv; no plugins,
no external links followed, HDF5_PLUGIN_PATH disabled).

| family | kind | objects | logical | notes |
|---|---|---|---|---|
| d-viirs (dev) | NetCDF4, 4 daily L3 SST granules | 4 | 47.4 MB | deflate L4 + shuffle, int16 + uint8 |
| d-nwm (dev) | Zarr v3 snapshots | 88 versions of 11 keys | 2.05 MB | small objects, zarr.json histories |
| v-l1 / v-l6ns / v-l9f | same values rewritten | 4 each | 46.0 / 43.8 / 61.4 MB | zlib level 1, 6 no-shuffle, 9 float |
| v-contig | contiguous, no filter | 4 | 448 MB | fill-dominated |
| v-mixed | deflate+fletcher32, LZF (unsupported filter), plain | 4 | 197.5 MB | |
| v-append | one key, 4 versions, appended time slices | 4 | 85.7 MB | history |
| v-z2zlib | Zarr v2 directory, numcodecs Zlib(5) | 494 (126 keys, 4 days) | 44.0 MB | |
| v-z3gz | Zarr v3 sharded (1080x2160 shards, 270x540 inner), gzip(5) | 139 (35 keys) | 43.3 MB | |
| v-rand | random float32 in HDF5, deflate | 1 | 13.6 MB | high-entropy control |
| h-wrf / h-wrff (held-out) | WRF output, 2 hourly files (history / files) | 2 | 135.9 MB | deflate L2 + shuffle, 201 datasets |
| h-chirts (held-out) | Zarr v3, zstd(5), CHIRTS-ERA5 Tmax/Tmin | 11 | 5.2 MB | chunk index 10 absent, nearest 9 used |
| m-bad (post-freeze) | truncated, bit-flipped, junk with HDF5 signature, bad gzip CRC, zlib + trailing bytes | 6 | 24.2 MB | lifecycle only |

Blocked sources: NOAA NCEI, MADIS, USGS CMGDS and SDRBench returned proxy 403, so there is no SDRBench or NOAA
held-out family (thin spot).

### Byte map (measured, raw/bytemap, code/inspect_h5.py)

- VIIRS granule: 10.21 MB = 9.25 MB chunk data + 0.96 MB metadata, chunk index and free space (9.4%); 19,800
  deflate chunks, all reproducible by zlib level 4.
- WRF file: 57.8 MB = 57.0 MB chunk data + 0.79 MB metadata/free (1.4%); 192 chunked datasets, 552 deflate chunks,
  all level 2.
- Contiguous and mixed variants: under 0.01% metadata.
- Zarr per-object cost in the store: v-z2zlib 44.0 MB logical to 49.7 MB stored, of which 5.2 MB is the optimizer's
  plan cache; d-nwm 2.05 MB to 2.56 MB (0.45 MB plan cache). The plan cache is 1 to 10% of allocation on small
  objects (v-z2zlib and v-z3gz 5.2 MB each) and is counted in every arm.
- Zarr v3 shard index: 16 bytes per inner chunk + 4 (crc32c), 260 bytes per 16-chunk shard; spec allows any inner
  order and gaps, so shard bytes are not canonical across writers.

### Value-level ceilings (dev, raw/dev/ceil-viirs.jsonl)

Four VIIRS days, sst + qual: stored 43.39 MB; best per field (zstd-19 shuffled for int16 sst, zstd-19 raw for uint8
qual) 35.53 MB, 18.1% under stored. Lorenzo prediction, temporal day-to-day differences and XOR are all worse than
shuffle alone (daily L3 granules share almost nothing: pair-minus-previous 8.30 MB vs 8.32 MB alone). zfp reversible
on int16 promoted to int32 is 3.5x larger than stored. The exact container path recovers 0.99 MB of the 7.87 MB gap
(12.6%).

## Exact alternative (Part B): zlepage

patches/02-zlepage-exact-zlib-splice.patch (on top of patch 01), standard-library Go only:

- A port of zlib's deflate_fast (levels 1-3) and deflate_slow (4-9) match finder and block splitting on the engine's
  existing exact DEFLATE writer (repIRzlibBlock), producing byte-identical zlib and raw DEFLATE streams. 126 of 126
  reference cases (14 inputs x levels 1-9 from zlib 1.3) reproduce (measured, also after the fix below).
- An HDF5 and zlib/gzip sniffer in the splice builder: every zlib unit and gzip member is inflated, the reproducing
  level found, and the unit becomes a splice PAGE (codec 0x5a, recipe = framing and level) over the decoded stream;
  anything that does not reproduce stays a raw COPY segment. Chunk index, metadata, free space, fletcher32 trailers
  and LZF chunks stay raw. No second chunk store: the decoded stream is an ordinary canonical body.
- Store feature "zlepage", required on open and in transfer capabilities.

Exactness (H1, measured): VIIRS 79,200 of 79,200 units, WRF 1,104 of 1,104 (level 2), every variant; the only refusals
are corrupted units (flip.nc 56, bad-CRC gzip 53). Re-encode runs at 36 to 83 MB/s of decoded output on the scientific files at levels 1-6,
17 MB/s on random floats and 6.2 MB/s at level 9 (single core, raw/dev/zle-scan-*.txt).

Post-freeze defect found by the scored run: on the contiguous variant the scanner met a false zlib header whose first
block was fixed-Huffman, and the parser's lazily built fixed tables were not initialized (nil dereference). Fixed in
patch 02 (repDFinitFixed before parsing); v-contig Z1 and Z1a rerun clean (raw/scored-fix).

## Scored comparison (frozen arms, measured, raw/scored)

Allocation after online convergence and offline compact, bytes. A/A spread (P1 vs P1b) is at most 4 KiB.

| family | logical | P0 pin default | P1 pin strong | Z1 proto strong | P1a pin, no charge | Z1a proto, no charge | Z1a vs P1a |
|---|---|---|---|---|---|---|---|
| h-wrf | 135,873,061 | 132,468,736 | 132,775,936 | 133,206,016 | 132,780,032 | 133,206,016 | +0.32% |
| h-wrff | 135,873,061 | 132,775,936 | 132,775,936 | 133,210,112 | 132,775,936 | 133,206,016 | +0.32% |
| h-chirts | 5,206,363 | 5,812,224 | 5,812,224 | 5,812,224 | 5,812,224 | 5,816,320 | +0.07% |
| d-viirs | 47,443,057 | 45,899,776 | 45,899,776 | 46,080,000 | 45,895,680 | 44,908,544 | -2.15% |
| v-l1 | 46,033,058 | 46,551,040 | 46,551,040 | 46,551,040 | 46,551,040 | 41,443,328 | -10.97% |
| v-l6ns | 43,789,388 | 44,482,560 | 44,482,560 | 44,482,560 | 44,482,560 | 44,482,560 | 0 |
| v-l9f | 61,434,801 | 62,386,176 | 62,386,176 | 62,386,176 | 62,386,176 | 62,386,176 | 0 |
| v-mixed | 197,506,053 | 107,655,168 | 107,655,168 | 107,896,832 | 107,655,168 | 107,896,832 | +0.22% |
| v-append | 85,716,344 | 37,048,320 | 37,122,048 | 37,089,280 | 37,126,144 | 37,093,376 | -0.09% |
| v-rand | 13,617,428 | 13,856,768 | 13,856,768 | 13,877,248 | 13,856,768 | 13,877,248 | +0.15% |
| v-contig | 447,930,368 | 48,644,096 | 48,644,096 | 48,644,096 (post-freeze) | 48,644,096 | 48,644,096 (post-freeze) | 0 |
| d-nwm | 2,048,030 | 2,560,000 | 2,650,112 | 2,650,112 | 2,650,112 | 2,650,112 | 0 |
| v-z2zlib | 44,015,928 | 50,864,128 | 49,659,904 | 49,659,904 | 49,664,000 | 49,664,000 | 0 |
| v-z3gz | 43,282,491 | 48,717,824 | 48,721,920 | 48,721,920 | 48,721,920 | 48,721,920 | 0 |

M1a (pin + patch 01, no charge) equals P1a within the A/A spread on every family: patch 01 changes nothing where
the pin's own options apply (d-nwm 7 and v-append 3 adoptions in every strong pin arm). Every arm read every version exactly and passed verify -deep.

Why production adopts nothing (measured trace, dev): on v-l1 the decoded stream prices 8.51 MB against 9.50 MB raw,
but the objective adds MigrationWeight 0.1 x the 8.5 MB rewrite, leaving a 1.2% gain per object, below MinGain (1%
of the partition) and MinSaving (2%). The Go DEFLATE-6 pack codec is also weaker than C zlib on the decoded stream
(VIIRS 0.98 of the raw price, level-9 file 1.05), so higher-level files cannot gain at all.

Costs of the prototype (measured; Z1 vs P1 unless noted):

- Optimizer CPU: d-viirs 28.8 s vs 1.0 s, h-wrf 140 s vs 17 s, v-l9f 292 s vs 0.9 s, v-z2zlib 61 s vs 1.1 s.
- Optimizer peak RSS: d-viirs 1.1 GB vs 0.24 GB, v-z2zlib 2.1 GB vs 0.24 GB (the prototype holds a whole object and
  its decoded bytes in memory, bounded at 256 MiB per object).
- Reads of adopted objects (Z1a vs P1a, warm p50): v-l1 4 KiB 9.9 ms vs 0.14 ms, 64 KiB 13.8 ms vs 0.17 ms, 1 MiB
  90 ms vs 1.8 ms, whole 46 MB 5.2 s CPU vs 0.26 s; d-viirs 4 KiB 1.9 ms vs 0.12 ms, whole 7.7 s vs 0.32 s. Any read
  inside a page re-encodes the whole chunk from its start, because a zlib stream cannot restart without the encoder's
  window and hash state. Objects not adopted read at pin speed.
- Plan cache: +0.4 MB on d-viirs and WRF from the splice options it records, which is the whole Z1 overhead.

## Lifecycle (Part C, measured, raw/life)

| check | result |
|---|---|
| reopen of an adopted store, whole reads | 4 of 4 exact |
| pin build opening a zlepage store | refused: "the store requires the zlepage feature, which this build does not support" |
| proto reading a pin store | exact (whole, 4 KiB) |
| closure export for a peer without zlepage | refused: "authority closure requires unsupported peer capabilities" |
| full closure imported by a pin build | refused at proof ("splice: page codec 90"), nothing published, verify ok |
| full closure imported by a proto build | 4 of 4 proved, verify ok |
| delete 2 of 4 adopted granules | exact; frees nothing until history is pruned (retained versions are GC roots; same in the pin) |
| delete + history prune | proto 41.44 to 22.13 MB, pin 46.55 to 24.65 MB, exact, verify ok |
| partial upload: one part then abort | invisible after maintenance, verify ok |
| one-part completion of a truncated file | exact, verify ok |
| malformed set (m-bad, post-freeze) | all 6 exact; corrupted units refused, junk with HDF5 signature has 0 units; proto 12.98 MB vs pin 15.76 MB because truncated and bit-flipped copies share decoded content |
| Zarr snapshot capture, rewrite, delete half, optimize, compact, read the captured manifests | d-nwm 11 of 11 and v-z2zlib 126 of 126 exact in pin and proto, verify ok |

Snapshots capture (key, manifest) atomically under one prefix and directory sync stays per file (non-atomic), so a
Zarr store restored from a snapshot is consistent, while one mirrored by sync can be observed mid-update (inferred
from the current semantics; unchanged by F45).

## Hypotheses (FROZEN.md)

| | outcome |
|---|---|
| H1 exactness | holds (100% of clean units, refusals only on corruption) |
| H2 production economics | holds (Z1 adopted nothing; within +0.4% of P1, the plan cache) |
| H3 END state | holds on dev (v-l1 -11.0%, d-viirs -2.2%, 0 on L6/L9, +0.15% on random); fails on held-out WRF (+0.3%, no gain) |
| H4 online convergence | holds with patch 01 (online = compacted within 8 KiB); without it 371 MB vs 41 MB (dev) |
| H5 read cost | whole-read part holds (20-24x CPU); the 4 KiB within 3x part fails (15-73x) |
| H6 Zarr small objects | holds (0 on v-z2zlib, v-z3gz, d-nwm, h-chirts) |
| H7 history | v-append shares its prefix (85.7 to 37.1 MB); daily granules show no cross-day sharing beyond metadata compression (inferred from allocation, not isolated) |
| H8 fence | holds |
| H9 value ceiling | holds (18.1% ceiling gap, 12.6% recovered) |

Decision rule outcome: zlepage fails the held-out (0 < 3%) and the read-cost conditions, so it is ranked research
only. Patch 01 meets its rule (H4, exact reads and verify).

## Roadmap and next development scope

1. Next DF: land patch 01 with focused tests: an adopted canonical stream reaches its compacted allocation online;
   reads and verify exact; crash between pack publish and pin publish leaves only collectable content.
2. Alternative or complement: make maintPackLoose count the compression gain of a large compressible loose chunk
   (today "no slack to win" skips it), which also covers other loose writers such as large DF105 components.
3. Legacy builds should report an unknown splice page codec as unsupported rather than corrupt (fence message).
4. The plan cache is 1-10% of allocation on small-object Zarr; cap or expire it.
5. zlepage only if a future workload has low-level deflate with shared decoded content (the m-bad pattern, -17.6%),
   and then only with a per-chunk decoded-page cache for reads, streaming construction to bound RSS, and a planner
   price that uses the cold codec.

## Method notes

- Serial runs, one fresh store per arm, arm order rotated per family; A/A repeat P1b; cold and warm read passes
  (perf-book chapter 2: turbo, cache and layout noise make single runs unreliable, so differences under the A/A
  spread count as no change).
- References read: HDF5 file format (v1 B-tree chunk keys: size, filter mask, offsets; filter pipeline, optional
  filters skipped per chunk via the mask); HDF5 filters (predefined IDs under 256, registered third-party IDs);
  Zarr v3 sharding codec (uint64 offset/nbytes index with crc32c, empty = 2^64-1, any order, gaps allowed); zfp
  reversible mode (bit-exact including NaN and signed zero); fpzip (lossless predictive coding, LLNL); FPC (Burtscher
  and Ratanaworabhan 2007, from prior knowledge, not re-read). Prior evidence: DF108/110/112-114, F38, F40, F42-F44.
- Production code stays standard-library Go; Python, h5py, zarr, zstd, zfpy and fpzip were used only for corpus
  generation and ceilings.

## Thin spots

- Two held-out families only (WRF HDF5, CHIRTS zstd Zarr); NOAA, USGS, MADIS and SDRBench were unreachable.
- No real HDF5 with SZIP, n-bit or scale-offset filters, and no HDF5 external links or virtual datasets.
- Read latencies come from one machine and one run per arm; only the A/A pair bounds the noise.
- H7 cross-day sharing is inferred from allocation, not measured by chunk overlap.
- The END-state ablation is a modelled policy, not a production configuration.

## Files

- FROZEN.md: frozen plan. STATE.md: lease and status. IDEAS.md: beyond-scope ideas.
- code/: lab harness (zeros3_f45lab_test.go.txt, tag f45lab: TestF39Build/Read/Delete, TestF45Life/Import/Snap),
  zlib lab tests (zeros3_f45zle_lab_test.go.txt), scored.sh, life.sh, build.sh, summarize.py, corpus and ceiling
  scripts.
- patches/: 01-canon-materialize-packs.patch (production candidate), 02-zlepage-exact-zlib-splice.patch (research;
  applies on top of 01; adds zeros3_f45zle.go, which can be appended to zeros3.go).
- raw/: dev, scored, scored-fix, life, bytemap.
