# DF201: a store's files outside packs are mended in place, and archives get recovery files

Contributor slot 2 to DF203, which integrates and runs the gates. Pin research/next 6bd62120 (DF196-DF199, engine 70e64a20). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. "Atlas" is in no branch; DF141, 156-159, 180-183, 187, 191 and the source were used, and par2 as a peer. Nothing here measures devices or independent failures.

## What was missing (raw/map_pin.txt, raw/propagate_pin.txt)
- **One bad sector outside packs had no way back.** Sets beside a store cover packs alone. A sector of `FORMAT.json`, the journal, a key, a snapshot, volume or tree root, a loose chunk or an open segment was final, and
  most of them keep the store shut. A damaged first block made the next open *delete* the open segment, new small objects included.
- **With domains** the metadata was there (DF156), but only as the seed of a new directory: one sector cost every commit since the last generation. A server that met such damage failed every later pass.
- `verify` calls a store sound that has lost a snapshot, volume or tree root.
- **An archive has each content once and no redundancy**: a block costs up to 4 MiB of every root in it, and the only help was a second copy.

## What was built (zeros3.go: 16j3, 16j4)
1. **Mending in place.** Damaged 64 KiB pieces of a file are taken from the newest metadata generation; all else in the file, with every later commit, stays. A file's own proof decides (name, checksum, chain of frames): a sound file is never written,
   a damaged one only if it is then sound as a whole, and sound records are never replaced by others.
2. **A generation beside stores without domains**, in `protect/meta`: one compressed copy, by DF156's capture. `protect init` turns it on (`PROTECT.json` version 3).
3. **When:** an owner's open that fails or would cut a segment; a server at its start, daily, on request and when a pass meets damage; `protect check` (looks) and `protect repair`.
4. History sealed or folded after the generation comes back as the raw frames that the generation has. `FORMAT.json` has a copy that is written before it.
5. Roots that are gone are listed, since nothing tells deleted from lost; `protect repair -missing` puts them back if all they name is there.
6. **`archive protect`**: a recovery file (16+2 by default) for an archive or any file, or k+m pieces for as many directories; `archive repair` takes copies, recovery files and pieces together; `zs3recover.py` does it with Python alone.

## Held out (code/HOLDOUT.md, committed at 0b8f7df7 before the fetch): 9 releases of grpc-go, 8 of client-go, one pass after each
| one bad 4 KiB block outside packs, then `protect repair` (120 trials each) | grpc-go | client-go |
|---|---|---|
| everything exact again: this engine | **120** | **120** |
| the pin | 16 | 13 (all in bytes the seal had retired already) |

| medians of 3 rounds, pin / pin again / new | grpc-go | client-go |
|---|---|---|
| server CPU, s | 25.65 / 25.88 / 26.08 | 17.41 / 18.07 / 17.27 |
| written, MB | 108.1 / 108.2 / 122.7 (**+13%**) | 121.5 / 121.4 / 155.3 (**+28%**) |
| store and sets, MB | 12.2 / 12.2 / 15.4 | 20.2 / 20.2 / 27.0 |

The final engine was tried again with two more seeds: 480 of 480. One of the first 240 had failed: a segment numbered by an older build, damaged at its start, was refused; the rule was narrowed.
A daily check reads 5.0 and 1.8 MB in 5 and 3 ms from the page cache.

**Expectations.** Met: exactness, CPU, repair at 1.5 times `verify -deep` (0.22 and 0.27 s). **Missed: bytes written (12% allowed) and size: the copy takes 20 and 25% of these small stores, not 8%.** It holds the open segment and the journal, so it is some MB
whatever the store holds (3.2 and 6.8 here). A staged pack that was synced for nothing is no longer: +7 and +14% written in one more round, after the fact (raw/life_after.jsonl).

**Recovery files** (raw/recovery_clientgo.txt; an archive of 3.1 MB, whole again of 20 trials):
| | bytes | 10 sectors | 40 sectors | a run of 11% | 3 runs of 1% | 5% cut off |
|---|---|---|---|---|---|---|
| `archive protect` | 14.5% | 20 | 2 | 20 | 19 | 20 |
| with `-m 4` | 27.4% | 20 | 19 | 20 | 20 | 20 |
| par2 with as many bytes | 14.2% | 20 | **20** | 0 | 20 | 20 |
| a second copy, damaged likewise | 100% | 0 | 0 | 16 | 12 | 0 |

par2 is better at scattered damage and faster (0.06 against 0.7 s CPU, of which the archive's verification is most). What is new here is that a store's own tool does it, checks the archive first, cuts pieces and leaves a reader behind.

## Limits
- What was written after the last generation is not covered; neither is a file whose copy is damaged at the same piece, nor the loss of the device. Stores with a remote get no generation, as before.
- A segment numbered by an older build (from 1 again after each open that found none) and damaged at its start is mended only if a publication unit in another piece shows that it is the same file.
- In a server flush logs are not checked, and damaged sealed history that has no copy waits for the next start.
- The older build opens a version 3 store and leaves its sets stale (raw/compat.txt). Stores protected without domains before need `protect init` again.
- Damage was written over files; unreadable sectors take the same path but were not produced. Crashes are panics at hooks. Files up to 1 TiB for recovery files, but nothing above 150 MB was run.

## Proof
- 14 tests (13 s) and a fuzz target; every covered file damaged in the middle, at its start, cut and gone; 40 random damages in which each byte must be the old or the damaged one; crash cuts; a server that mends under writers. raw/tests.txt.
- 18 of 19 planted defects are caught, the last one is a second proof (raw/defects.txt). Tests found three of my own: a mend cut a file that had grown meanwhile; one could replace a new segment by an older one of the same name; one restored
  content and then took it away. The second came up only in the lab with the pin's build, and led to names that never repeat.

## For DF203
- **Taken:** sections 16j3 and 16j4, `PROTECT.json` version 3, `protect/meta`, `protect/FORMAT.json`, `archive protect`, flags `protect repair -missing` and `-domain`, field `metadata` of `/_zeros3/v1/repair`. No store feature, no journal record.
- **A new way to write FORMAT.json must go through `writeFormatFile`**, and a new kind of store file needs a class in `protMetaClass` (as before) and, if it can prove itself, a case in `mendJudge`. A file that changes in place needs one in `mendGrows` or `mendMayDiffer`.
- Segment files are now numbered from the clock (microseconds) instead of 1; only their order was ever used.
- `scanSegmentFile` is split (`scanSegmentRecords`), `protEncode` too (`protEncodeBody`), `protGenTable` reads through `protPieceReader`. `protectRepair` keeps its signature.
- Regenerate source map (two rows added in srcmap.py) and producer sums; add the costs of 14 tests.
