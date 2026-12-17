# DF40 method

## A. Cost map and oracle
1. **Baseline cost map** (`zeros3_df40_cost_test.go`, build tag `df40cost`; `raw/dev-baseline.jsonl`). On the
   DF39-shape journal it runs ingest, 4 churn rounds (20% overwrite, 3% delete, 2% copy, re-put) and a keep-last-2
   prune over the dev inputs. After each stage it records allocated bytes (st_blocks) per store class and the
   journal record-type breakdown.
   - The journal costs 516 B per mutation on npmA, ~493 B of it a JSON V2 PUT payload.
   - DEFLATE of the exact frame stream in frame-aligned blocks gives ratio ≈ 0.28 at any block size from 64 KiB to
     4 MiB. Level 9 adds 2–3%.
   - Entropy that no lossless encoding removes: about 68 B per PUT (SHA-256, MD5, UUID randomness).
2. **Independent oracle** (`df40Oracle`). It copies the raw logical journal into a fresh store with no
   checkpoint and no seal, replays it, and builds the namespace through `lookupObject` and the history through
   version listing. Live, sealed, reopened (with and without checkpoint) and unsealed stores must all equal it.
3. **B1 screen** (`zeros3_df40_b1_test.go`, `raw/b1-screen.jsonl`). It transcodes a real journal into candidate
   frame encodings (JSON, compact `ZJP1`, compact + Previous back-reference), checks that re-framing reproduces
   the original bytes exactly, and measures raw and sealed bytes. Compact payloads were chosen from this screen:
   −57% raw, −19% sealed.

## B. Construction
- **B2 seal.** Format, publication order and detection: DESIGN.md §3–6.
  - Policy: seal to the durable end, or to the published checkpoint when it covers ≥ 1 MiB.
  - No checkpoint is forced. Forcing one cost a 458 KB `namespace-v4.zck` on npmA, more than the sealed history.
- **B3.** `journalBlockHashes` takes the sealed prefix's block hashes and partial-block SHA-256 state from the
  descriptor. `TestDF40ReopenReadsLittle` asserts that a checkpoint open inflates ≤ 1 sealed block. Sealed
  sequential scans decode 3 blocks ahead on other cores.
- **B1.** Compact payloads in v1 frames, fenced lazily by `journalcompact`.
- **Phase C.** Per-object metadata accounting on npmA: manifests are 609 B per version, the largest metadata class
  once the journal is sealed. The existing FB09 binary manifest (`manifestbin`) cuts that to 337 B. It is now the
  default for new stores under the same lazy-fence pattern. Measured but not built: IDEAS 2–3.

## D. Lifecycle evidence (all in `zeros3_df40_test.go` / `zeros3_df40_fuzz_test.go`)
| check | test |
|---|---|
| round trip, incremental seal, checkpoint past/at sealed end, unseal | `TestDF40SealRoundTrip` |
| 12 damage cases refuse (owner, shared, inspect, salvage) | `TestDF40SealDamageRefuses` |
| compact frames: fence, oracle, tamper refusal, off switch | `TestDF40CompactFrames` |
| old/new binary matrix (DF39 a87a40f, pre-Features dfbb) | `TestDF40Compat`, `TestDF40PrefeatureBinaryManifests` |
| SIGKILL at 4 seal boundaries × {first, incremental} + 2 unseal boundaries | `TestDF40SealKill` |
| real write faults (RLIMIT_FSIZE → EFBIG) at two points | `TestDF40SealWriteFault` |
| seal under concurrent writers, readers, shared opener (race detector) | `TestDF40SealConcurrent` |
| DF38 managed backup of a sealed store, reader and local restore | `TestDF40ManagedBackupSealed` |
| B3: checkpoint open reads ≤ 1 sealed block | `TestDF40ReopenReadsLittle` |
| fuzz: descriptor, segment index, block decoder (60 s each) | `FuzzDF40Seal*` |
| 9 mutants, all killed (again on the final engine) | `raw/mutants.log`, `raw/mutants-final.log` (`code/mutants.py`) |

## E. Integrated A/B
`code/ab.sh` builds the DF39 engine (`a87a40f`) and the candidate with the same profile test
(`zeros3_df40_profile_test.go`, which uses only APIs both engines have) and interleaves the arms. Rules are frozen
in FROZEN.md before the holdout fetch, and `code/rules.py` applies them.
