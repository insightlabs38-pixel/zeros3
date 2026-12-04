# DF33 ledger

Run token `e5f61c9457aa91a9db494c2411c109ae`; claimed 2026-12-04T08:06Z by fast-forward on research/next.

## Pins and reconciliation (at claim)
- Baseline engine: DF32 close `195bb29bddad93460d34be24b7adeec53f66a140` (DF32_EFFECTIVE, tested `923d85a`). Frozen main
  `2ac9caba60cc050a595cefef7b791aa718803c0e` (unchanged). Go 1.27.0 (go.mod).
- Audit refs read (read-only): `audit/df-f7-f14` at `4e8644d3e06d23da1156cff6572627eb46d40a67` (F19 closed
  NEGATIVE_WITH_EVIDENCE); `audit/dot` at `b8346f5627311d02c3fe08b5bdca66354c538983` (MA20 active).
- Q1 contract `testing-harnesses/qualification/Q1/NEXT_DF_QUALIFICATION.md`; previous summary `DF32/raw/qual/summary.tsv`.
- DF32's hand-off for DF33 (`DF32/IDEAS.md`): dictionary trials stay out of the planner; price any rule per trial.
  DF33 keeps that: the selector runs in pack staging, not in planning.
- None of F15's three patches had been integrated by DF29-DF32 (checked: no `coverPackDict`, `wins`, or
  `nativeDictMaxBytes` at `195bb29`); both F15 candidate patches and Dot MA5-002/MA6-001/MA7-001 still apply.
- Physical dictionary copies: one codec-7 record first (stream from a reset model, named by the dictionary digest
  that block headers cite) and one last (`ZSND` + stream). Both are LZRC streams; `packDictCopy` repairs either from
  the other. Stubs of offloaded packs carry the stream once more in the local read index (kind 2), so remote
  sparse reads never fetch a dictionary. Blocks resolve their dictionary by digest within their own pack, so a
  pack could hold several dictionaries without a format change (used by the B3 instrument).

## Hypotheses (ranked at start) and outcome
| # | hypothesis | outcome |
|---|---|---|
| H1 | Incumbent-aware COVER at 32 KiB keeps F15's gain without F15-002 (binB) | confirmed on dev: binB keeps the DF23 dictionary; same bytes as COVER elsewhere |
| H2 | Sizing by trial up to the record limit (256 KiB - 4) adds most of the remaining gain at bounded read cost | dev -5.0% cold bytes, no family grows; see README |
| H3 | Several dictionaries per pack (F17) add a further 2-25% | refuted once the single context is sized: second dictionary loses on 6 of 7 dev families even with an oracle assignment; mixed pack -0.8..-1.1% (`raw/multi-oracle.txt`) |
| H4 | Cross-record restart context (F18 D8 chained roots) is worth a new mode | not built: versioned families are served by delta lanes (F15 headroom), and predecessor chains break independent access; deferred (IDEAS) |
| H5 | Window pool removes the large-dictionary decode penalty | adopted (F15-012); read CPU equal or lower on every dev family |

## Milestones
- 08:06 claim. 08:17 incumbent panel reproduces F15's engine-base bytes exactly (jsonA 756,270; ts-js 5,534,154; npmA 3,440,856).
- 08:23 variants cover / inc / big screened on 13 dev families (`raw/dev-screen.jsonl`).
- 08:27 selector made concurrent (candidates trial coded in parallel): same choices, selection wall -49..-63%.
- 08:36 B3 oracle: second dictionary refuted.
- Remote lane (DF22 shaper, 20 ms, 200 Mbit/s) added; exit hang fixed (idle keep-alive connections).
- Stub read index: dictionary copies dropped from the index (only the cited copy is ever looked up there);
  local stub cost of the larger dictionaries halved (dev local stub bytes +16.5% -> +7.5%).
- c59a14d checkpoint; dev rerun on it (2 clean reps, `raw/dev-final.jsonl`); 03a2ee7 FROZEN.md committed before
  the holdout fetch; holdout R1-R6 pass (67c0461, `raw/holdout-rules.txt`).
- Mutation checks 7/7 killed (M6, the incumbent candidate, needed a new assertion: `raw/mutants.txt`); fuzz, old reader.
- f68e8f6 frozen; root-qualify strict PASS on it (`raw/qual-first/`), then targeted race found a data race in the
  selector (trial workers read the candidate/cost slices while the stager appended; values were right because the
  cost slice had spare capacity, but the access was unsynchronized): 13 race failures, one cause
  (`raw/race-first/`). Fixed in a215479 (workers own their candidate and a preallocated slot). Same choices: holdout
  cold packs byte-identical (`raw/holdout-racefix.jsonl`). Root suite, race and fuzz rerun on the fixed identity.
  Note: heartbeat commit 0905867 also carries the staged rename raw/qual -> raw/qual-first (evidence only).

## Audit dispositions
| item | disposition | note |
|---|---|---|
| F15-001 / N4 COVER cold dictionary | adopt (adapted) | candidates include the DF23 dictionary and sizes; admission against no dictionary per probed block; two copies charged |
| F15-002 binB regression | fixed | incumbent is a candidate; binB unchanged on dev |
| F15-004 / D12 / F15-X larger pack dictionary | adopt (adapted) | single codec-7 record up to 256 KiB - 4, store feature `packndict2`; no multipart record (not needed: see B3 and IDEAS) |
| F15-012 / N5 window pool | adopt | plus the parallel block decoder skips its scratch window when the pool is present |
| F17-001 / D2 multi-dictionary | refuted at sized contexts (dev oracle); mixed packs deferred | `zeros3_df33_oracle_test.go` |
| F18 D8 chained roots | defer | IDEAS |
| F18 D15 cold details | partial | admission vs incumbent done; one-block digests and copy count left to DF35 |
| Dot MA6-001 encoder scratch base | adopt | exact (identical streams, unit tests) |
| Dot MA7-001 training suffix copy | adopt | exact; still used for DEFLATE pack dictionaries and the DF23 candidate |
| Dot MA5-002 span window pool | superseded for dictionary blocks by F15-012; dictionary-less spans unchanged | no throughput gain measured by Dot |
| Dot MA6-002/003 decoder/parse kernels | defer | not dictionary related; Dot marks them PROMISING_NEEDS_VALIDATION |
| F8-002 / F18-006 store-copy identity | not touched | owner decision; DF33 does not change remote or retention code |

## At close
- Audit refs rechecked: `audit/df-f7-f14` unchanged at `4e8644d3`; `audit/dot` advanced to `b155cfea` (MA20-MA25,
  LR13-LR15; namespace, transfer and snapshot metadata). No new CRITICAL/HIGH finding. MA20-005 (read-index entry table) and MA20-008 (buildRemoteReadIndex output
  buffer, paired +31% wall) touch the index builder DF33 changed: defer (LOW, exact-performance only; DF36).
- Root-suite flake `TestFB08NativeStreamKeepsVerifiedPrefix` (not DF33 code; not Q1 L-20): the test negotiates the
  resume bitmap before waiting for the handler's flush. DF32 binary 5/300 isolated, 49/800 loaded; DF33 0/300, 43/800.
  Acknowledged once as prior-failure; fix handed off (wait on `done` before `nativeBatchNegotiate`).
- Tested revision `0905867` (engine `f1fcbb9c`); main unchanged at `2ac9caba`.
