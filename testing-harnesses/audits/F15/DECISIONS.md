# F15 decisions, architectures and handoffs

## Headroom (cdc lane cold pack bytes; full table with every contract: `raw/headroom.tsv`, `code/headroom.py`)
Engine columns are real stores (pack framing of 96 B/record included). Research columns are the same distinct CDC
chunks coded by the engine's LZRC in the engine's block layout, framing excluded, dictionary copies as stated.

| family | engine base | patch v3 | prototype <=256 KiB | 1 MiB pack dict (2 copies) | 1 MiB solid groups (read amp) | solid LZRC |
|---|---:|---:|---:|---:|---:|---:|
| jsonA | 756,270 | 460,574 | 438,481 | 486,561 | 277,581 (42.7x) | 261,185 |
| npmA | 3,440,856 | 3,185,177 | 2,916,574 | 2,574,695 | 1,781,559 (86.3x) | 1,350,410 |
| binA | 6,334,442 | 6,312,142 | 6,228,344 | 6,421,539 | 5,851,786 (6.2x) | 5,624,209 |
| ts-js | 5,534,154 | 5,457,327 | 4,978,431 | 4,577,999 | 4,787,600 (6.3x) | 1,377,399 |
| esb-elf | 13,867,906 | 13,810,039 | 13,439,382 | 12,877,633 | - | 9,172,990 |
| npmB (holdout) | 3,625,720 | 3,464,948 | 3,258,803 | 3,039,633 | 2,448,257 (28.4x) | - |
| jsonB (holdout) | 3,436,381 | 2,933,766 | 2,134,682 | 1,583,793 | 857,150 (24.3x) | - |
| binB (holdout) | 18,648,775 | 18,659,566 | 18,339,845 | 18,216,177 | 16,100,175 (6.0x) | - |
| can-json (holdout) | 1,203,935 | 1,059,410 | 884,222 | 717,952 | 922,334 (3.4x) | - |
| rollup-node (holdout) | 2,704,475 | 2,660,467 | 2,509,150 | 2,332,302 | 2,442,947 (7.4x) | - |

Versioned families are served best by the engine's delta lane (def-archive cold pack, patch v3 / prototype):
ts-js 1,660,450 / 1,613,388, esb-elf 5,690,916 / 5,690,916, can-json 450,605 / 445,243, rollup-node 1,496,699 /
1,496,699. Whole-object pairwise controls without block access (`raw/controls.jsonl`) show what is left there:
ts-js lzma9e conditional on the previous version 1,162,045 (zstd-19 patch-from 1,201,774), esb-elf 4,837,282
(5,372,666), so the residual for versions lies in the delta lane's own coding, not in shared context. bert, rnd and
tgz are within 1% of every contract (no structure to share). Outside the cold pack, a
small-object store also pays its metadata: npmA manifests 733,962 B stored and journal 915,073 B against a
3,185,177 B cold pack (F15-005), and 64-160 B per record of block-table and pack framing (F15-006).

Decomposition of the jsonA gap (engine base 756,270 -> solid 261,185, same records): dictionary *selection*
295,696 B (patch v3), dictionary *size* (32 KiB -> 256 KiB) 22,093 B more; framing 95,528 B (block tables
40,824 + pack framing 54,704); the rest is cross-record context that only solid groups recover (42.7x read
amplification). On the research contract (framing excluded) a 1 MiB dictionary pays only with one stored copy
(333,662 one copy, 486,561 two copies, 32 KiB COVER 403,972). npmA: selection 255,679 B and size (to 256 KiB)
268,603 B on the engine; on the research contract COVER 32 KiB 2,940,897 -> 1 MiB two copies 2,574,695 -> solid
1 MiB groups 1,781,559 (86x).

## Decision table
| mechanism | measured benefit | complete costs | conditions | evidence | alternatives | disposition |
|---|---|---|---|---|---|---|
| COVER selection of the 32 KiB cold dictionary + trial admission (patch v3, F15-001) | dev -1.29 MB (16 stores), holdout -1.40 MB (-2.57%), jsonA -39% | +7-38% rebalance CPU (noisy, bounded: 4 MiB sample, 32 x 16 KiB trial); no format, reader or lifecycle change | any cold pack; binB +0.06-0.09% (F15-002) | real engine, frozen holdout, verify -deep, old-binary read, unit + mutation tests, targeted suite PASS; root suite NOT RUN | legacy sampling; COVER k/d per pack (-0.2% to -2.6%, F15-I019); zstd-19 trained dictionary is 8.7% smaller on jsonA (entropy tables, F15-I018) | INTEGRATE_CANDIDATE |
| Pack dictionary above 32 KiB, size by trial (F15-004, prototype F15-X) | 256 KiB cap: further -3.48 MB over 22 stores (jsonB -27%, can-json -16.5%, ts-js -8.8%, npmA -8.4%); 1 MiB research codec on holdout -4% to -47% | format change (codec-7 length rule; 1 MiB needs multi-record dictionaries or a larger record limit); store feature flag needed (an old binary reports every chunk missing); prime 7-37 ms per pack open; dictionary copied into the window per block read; encode CPU up to 3x on binB at 1 MiB | packs over ~2 MiB of related records | research codec with fresh-process decode + damage refusal on frozen holdout; engine prototype on all 22 stores with verify -deep and a delete/prune/gc/repack lifecycle test | solid groups (needs whole-unit reads), out-of-sample library (refuted) | DEEPEN (F16) |
| Dictionary window pool for LZRC reads (F15-012) | full-decode CPU -0% to -22% on current-format stores; removes the extra decode CPU of larger dictionaries | one pooled window (dictionary + 64 KiB) per concurrent reader per cached dictionary; no format change | cold reads | real engine, 9 store pairs x 5 runs, verify -deep, race and mutation-checked unit test, targeted suite PASS; root suite NOT RUN | two-segment window in the decoder (hot-loop branch) | INTEGRATE_CANDIDATE |
| Persistent collection library, out of sample (F15-003) | none: loses to the pack's own 32 KiB dictionary on all 3 holdout collections | shared-base retention, replication, generations | - | holdout, frozen | pack-scope dictionary | REJECT |
| Solid 1 MiB groups (F15-008) | npmA -40%, jsonB -69% vs 32 KiB COVER | 6-86x read amplification | whole-object reads only | research, holdout | pack dictionaries | HOLD (F17 archive class) |
| Metadata coding: journal segments, manifest dictionary (F15-005) | npmA about -1.4 MB of a 5.1 MB store | journal format change, manifest record codec | small-object stores | measured compressibility, no prototype | binary manifests | DEEPEN (F16) |
| Block-table digests for one-block records (F15-006) | 64 B per small record (jsonA 7.9% of cold pack) | format change | small records | by construction from the layout | none | DEEPEN (F16) |
| PPM-class coder for text records (F15-009) | -13% at 32 KiB on JS, nothing at 1 MiB | new coder, decode speed, model snapshot memory | text-class packs | external estimate only | larger dictionary | HOLD (F18) |
| In-place anchor library (F15-010) | none | - | - | dev, refuted | COVER | REJECT |

## Ranked architectures (strongest tested first)
1. **Pack-scope selected context**: cold packs keep restartable 64 KiB LZRC blocks; each pack carries one dictionary
   selected by COVER from its own records, sized by trial (32 KiB to 1 MiB). Tested: engine patch at 32 KiB
   (holdout accepted), engine prototype to 256 KiB (22 stores), research codec at 1 MiB (holdout accepted).
   Falsifiers: (a) the gain vanishing when packs are rebuilt from small incremental batches (pack size below
   ~2 MiB of related data); (b) read tail latency of the first block per pack open above budget once the
   dictionary is 1 MiB (prime 7-37 ms measured in a contended process; full-decode CPU of 256 KiB dictionaries
   measured +8% to +65% with a per-block dictionary copy and at or below the 32 KiB copy path with the window
   pool, `raw/decode_timing_pool.txt`); (c) two-copy durability cost making the ladder pick 32 KiB on most
   production packs.
2. **Metadata as a coded stream**: journal sealed in compressed segments and manifests coded with a shared
   context; untested as a format, measured as compressibility only. Falsifier: recovery, audit or replication
   requirements that need record-level raw journal access.
3. **Solid archive groups** with whole-object access: the largest byte win measured; falsified for general
   object storage by its read amplification (F13), viable only as an explicit archive class.
4. **Context-model entropy stage** for text: estimate only; falsifier: decode throughput or model memory.
5. Rejected: out-of-sample collection libraries (holdout), in-place anchors (dev).

The separation between CDC, delta lanes and the cold codec does cost compression, but not where the hypothesis
expected: across unrelated objects the loss is the cold codec's context (dictionary selection and size), not
the absence of a collection-wide phrase graph; for versions the delta lanes already beat every context method.

## Native port, format and lifecycle sketch (pack-scope dictionary)
- Format: codec 7 keeps its stream semantics; the length rule becomes `logical <= nativeDictMaxBytes + 4`
  (prototype). For > 256 KiB, a dictionary is a run of codec-7 records (part i of n, each <= 256 KiB, one
  digest over the concatenation) so `maxPackedChunkBytes` buffers stay valid; the block header's dictionary
  digest names the concatenation. A new store feature (as `packBlockedFeature` does) makes older binaries refuse
  the store instead of reporting chunks missing (observed on the prototype store, `raw/big_oldbinary_verify.txt`).
- Reader: cache the decoded dictionary and model per pack (exists for 32 KiB) and keep a pool of decode windows
  whose prefix already holds the dictionary (`patches/F15-dict-window-pool.patch`, F15-012): `verify -deep` CPU
  of the 256 KiB prototype stores drops from +8%..+65% over the 32 KiB stores to 0.9-1.05x of them.
- Writer: COVER over a bounded sample (prototype 32 MiB, 2^22 table), candidate sizes by trial against the
  incumbent including the two stored copies (fixes F15-002 too); CPU bounded by sample and probe sizes.
- Lifecycle: the dictionary is pack-local, so gc/repack retire it with its pack and rebuild one for the
  survivors (TestF15XBigDictLifecycle: delete half, prune history, gc, repack, verify -deep). No shared-base
  refcounts, no cross-pack closure, blast radius = one pack (already true at 32 KiB).
- Migration: stores keep reading 32 KiB codec-7 packs; repack/rebalance writes larger dictionaries only where
  the feature is enabled; fallback is the 32 KiB path (prototype keeps it as the incumbent).
- Gates missing: root suite, race, fuzz of the codec-7 length rule, read-latency measurement on a quiet host,
  remote/replication byte accounting, review at the live development head.

## Handoffs
- **F16 (representation/layout)**: pack dictionary size and multi-record dictionary format (F15-004, F15-I005,
  F15-I006, F15-I015); journal and manifest coding (F15-005, F15-I011, F15-I012); one-block record digests and
  pack-level dictionary digest (F15-006); one cold encoding path for repack and rebalance (F15-011); single
  dictionary copy question (F15-I007).
- **F17 (selection/retention)**: dictionaries are pack-local and need no retention policy; an archive class with
  solid groups is the one place large read amplification buys bytes (F15-008); collection libraries need no
  retention design because they lost (F15-003).
- **F18 (remaining opportunities)**: per-pack coder choice for text (F15-009), hybrid model-prime dictionaries
  (F15-I013), COVER for hot/warm DEFLATE dictionaries (F15-I017), BCJ for executables (F15-I014, small).
