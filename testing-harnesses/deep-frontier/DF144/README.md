# DF144: journal history folded into what it still means

The journal kept one frame per commit forever, about 75 incompressible bytes after sealing (DF40). Maintenance now replaces a
range of sealed segments with a *run*: the original frames of that range that still matter, in order, with their sequences.
Superseded roots go. Retained versions, open uploads, and deletions whose target is older than the range stay. Replay gives the
same namespace, history and sequences as every original frame. Commits, acknowledgement and the raw log are unchanged.

Held-out run, one record per append, real server and client (`code/HOLDOUT.md`, inputs fixed before fetching; 3 interleaved
rounds, medians; 69300 appends of 5.9 MB; every stream restored exactly and passed deep verification; `raw/holdout.md`):

| | journal, settled | whole store, settled | written while ingesting | ingest CPU | ack p50 / p99 |
|---|---|---|---|---|---|
| pin | 5.12 MB | 5.78 MB | 383 MB | 35.9 s | 0.675 / 1.90 ms |
| DF144 (A / A) | **0.19 / 0.19 MB** | **0.78 / 0.77 MB** | 383 MB | 36.2 / 36.6 s | 0.679 / 1.83, 0.688 / 1.94 ms |

At 16 records per append nothing changes: the whole journal is 0.5 MB, below the 1 MiB at which maintenance first seals.

Sealed history in bytes per commit, 120000 commits, two rounds per arm (`raw/lab.txt`; open = replay without a checkpoint):

| workload | pin | simplest compaction | DF144 | maintenance writes: pin / simplest / DF144 | open ms: pin / DF144 |
|---|---|---|---|---|---|
| append to 16 streams | 74.0 | 1.5 | **1.5** | 75 / 76 / 76 | 138 / 49 |
| overwrite 2000 objects, versions pruned | 165 | 4.1 | **20.7** | 167 / 187 / 210 | 393 / 111 |
| short-lived objects | 92 | 1.3 | **4.2** | 93 / 100 / 104 | 384 / 56 |
| half new, half overwritten | 121 | 38.7 | **47.5** | 122 / 266 / 216 | 344 / 142 |
| overwrite, every version retained | 149 | 82.7 | **88.1** | 150 / 432 / 255 | 258 / 172 |
| new objects only | 75.4 | 67.4 | 75.4 | 76 / 242 / 77 | 213 / 204 |

- "Simplest compaction" rewrites the whole history at every seal. It is a little smaller, but its writes grow with the store: at
  360000 new objects 666 bytes per commit against 94 (`raw/scale.txt`). At 480000 appends DF144's history is 0.2 MB in all.
- **Policy.** A fold takes the largest newest range of which a third or more is superseded. Each row is written at most about
  twice per row removed, foldable history stays under about 1.5 times what is retained, and an insert-only store never folds.
- **Costs.** Up to 13 µs more maintenance CPU per commit, and temporary space for the run (peak 7.8 MB against 3.0 MB with every
  version retained). Commits do not wait; ingest time stayed inside the A/A spread.
- **Prior art, same durability.** SQLite reuses its WAL once a checkpoint holds the content; RocksDB starts a new MANIFEST from a
  full snapshot; restic writes new index files that supersede old ones. All drop log content only after its replacement is durable.
  The first two rewrite full state; folding ranges avoids that, and keeps the journal, not a checkpoint, as authority.
- **Negative.** Rewriting every segment as a run saves 12% on insert-only stores for 3 to 7 times the writes: not adopted. Stopping
  a seal at the checkpoint left up to 2.6 MB raw, so a folding store now seals past it and splits the segment around it.

## Format and safety

Descriptor `ZJM1` version 2 (only once a run exists), run files `run-*.zjr` (`ZJR1`), record type 13 (an archived version, valid
only in runs), store feature `journalfold`, `FORMAT.json` field `journal_fold`. Publication: feature, run synced and read back,
descriptor, then deletion under the reader lease. New stores fold by default (`ZEROS3_JOURNAL_FOLD=off` opts out). Older stores
never do until `journal seal -fold`. Builds before DF144 refuse a folded store; `journal unseal` writes a plain journal they read
(`raw/compat.txt`, `docs/OPERATIONS.md`). A read, cursor or checkpoint inside a run is an explicit error or a replay, never a guess.

## Contract

- **DF145, DF146, DF147:** a sealed frame is durable and may be rewritten if a later one supersedes its key, so do not keep offsets or
  digests of frames outside the journal: keep the sequence. A new record type must be taught to `readFoldRow` and `foldPlan.keep`;
  until then a range that holds it is not folded (reported, nothing lost). A receipt that must outlive its root must not live only in a
  PUT frame. Group commit is unaffected: folds only read sealed, fsynced history. Grouped (v2) journals do not seal or fold.
- **DF156:** history files are immutable and named by range and digest, so copy the new ones, then the descriptor. A fold replaces
  files, so a copier of a live store must hold the reader lease; backup and handoff copy the journal of a stopped one. Per-commit
  audit needs archived segments.

## Limits

- The journal below 1 MiB unsealed, the newest segment and the namespace checkpoint (a second copy of retained state) are not reduced.
- The first maintenance pass after an open reads the sealed history once to count it. Past 32 million rows planning memory grows.
- `journal salvage` cannot cut inside folded history. After an unseal, sequences and journal identity are new.

Tests: `raw/tests.txt` (selection, both modes, race, fuzz, time per new test). Ten new tests and a fuzz target have no
recorded cost yet. `raw/lab.txt` ran on commit ad63786b; after it only the pass cap and a report field changed in the engine.
Broad gates were not run: they are DF147's. Producer sums are left for the combined tree.
