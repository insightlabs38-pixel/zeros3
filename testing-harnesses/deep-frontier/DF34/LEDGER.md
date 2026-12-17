# DF34 ledger

Run token `c089d0709991c4553cc83c82596070f1`; claimed 2026-12-04T11:02Z (80a09fe) by fast-forward on research/next.

## Pins and reconciliation (at claim)
- Baseline engine: DF33 close `9fc385045f5b954d3e990c5c774d210deb470823` (DF33_EFFECTIVE, tested 0905867, engine
  f1fcbb9c). Frozen main `2ac9caba60cc050a595cefef7b791aa718803c0e` (unchanged). Go 1.27.0 (go.mod).
- Audit refs (read-only): `audit/df-f7-f14` at `4e8644d3` (F19 closed NEGATIVE_WITH_EVIDENCE; F18 queue and
  research patches at base 48f26a3); `audit/dot` at `12607aac` (LR18 active; MA28 closed).
- Q1 contract read; previous summary DF33/raw/qual/summary.tsv (2161 tests). DF32 made planning parallel and exact;
  DF33 sized cold pack dictionaries in staging and handed DF34 "the planner still prices cold records without the
  pack dictionary".
- Located: discovery `generate` / `regionCands` / `rgCandidates`, `memOpts(Par)`, `pairOpts`, `packPriceLen`
  (DEFLATE-6 upper bound for cold), `solve` / `searchB7` / `searchGroups` / `oracle` (exhaustive <= 2^10 with read
  pricing), plan cache settled partitions (`partSig`).

## Hypotheses (ranked at start) and outcome
| # | hypothesis | outcome |
|---|---|---|
| H1 | F18-010/N9 forced-root candidate still pays on the DF33 engine | reproduced exactly: F18 holdout -1.58% hot, -1.46% cold; holdout2 -0.34% whole store; dev 0; fresh DF34 holdout 0 (all frozen rules pass). Adopted |
| H2 | Planned savings diverge from realized (DF17's under-scaling) | refuted for hot: within 0.2-0.7%. Confirmed for cold: model overstates savings by 25-36% (I1) |
| H3 | The global search leaves regret on small partitions | refuted: 0 regret on all 46 exactly enumerable partitions (dev, F18 holdout); version partitions too large to enumerate (I3) |
| H4 | Lazy exact LZRC pricing of selected options | not built: H2 shows the error is pack-level (dictionary) and its decision impact is unmeasured; handed off as I1 with the discriminating experiment |
| H5 | F19-I009 CDC start fixes incremental path dependence | not evaluated (needs an incremental-state harness); I2 |

## Milestones
- 11:02 claim. 11:05 F18 panels fetched; dev base reproduces F18's final 43,782,144 B exactly.
- 11:09 N9 screening (raw/n9.jsonl); 11:14 cold lanes (raw/cold.jsonl); oracle (raw/oracle.jsonl).
- 11:16 FROZEN.md committed (ada8bc7) before the df34 fetch; 11:27 holdout done, R1-R5 pass, gain 0.
- MA17-001 adopted with a deterministic test (mutant: second wait returns nil while the old operation runs).

## Audit dispositions
| item | disposition | note |
|---|---|---|
| F18-010 / N9 forced root | adopt (native: `rootCands`, byKey lookup instead of F18's O(N) scan per target) | unit test + holdouts |
| F18-002 single locality | not adopted (DF32 measured +0.53% bytes) | unchanged |
| F18-003 / D4 encoder-aware estimate | defer | estimate gating not pursued; exact pricing hand-off I1 |
| F18-004 / N6 level start | defer (F18 frozen holdouts failed); I3 B&B instead | oracle shows no regret where enumerable |
| F18-005 chain model | refuted (F18) | no change |
| D7 history read cost, D11 lifetime | defer (DF36/DF37) | N9 read effect reported |
| F19-003 / F19-I009 path dependence | defer (I2) | needs incremental harness |
| F19-011 / F8-002 / F18-006 store-copy identity (HIGH) | owner decision, not touched | DF34 changes no remote/collect code |
| Dot MA17-001 grace period (HIGH, PATCH_READY since 923d85a, never dispositioned) | adopt (exact patch) | `TestDF34GraceKeepsTimedOutEpoch` |
| Dot LOW performance items (MA6, MA9-MA27) | not applicable | none in planner pricing/search |

## Qualification and close
- d4168f1 frozen (engine 07c18cfa). Root-qualify strict PASS (run 20261204T113247Z-5d949e4b9d24), race clean,
  fuzz, mutants, build, old reader: raw/qualification.txt.
- Authority gate: 151 pre-existing G1 failures; per-test vs DF33 differs in TestDF21LocatorRunsLifecycle (flaky on
  both) and TestDF27KeptRecordDepth, investigated: G1 hook `g1Retire` marks retired a chunk still named by a
  CDC-authoritative older version; the same broken state appears at step 8 with the root candidate disabled
  (code/zeros3_df34_g1debug_test.go.txt). Not an engine regression; hand-off to the Q series (exempt chunks named
  by CDC-authoritative manifests in g1Retire). Separately TestB6JointMoveOnly panics in G1 mode on both engines.
- At close: `audit/df-f7-f14` unchanged at 4e8644d3; `audit/dot` advanced to e00c7d41 (MA29, MA30 closed, LR20
  active): no new CRITICAL/HIGH; LOW items not applicable to the planner. Main unchanged at 2ac9caba.
- New-range identity: every DF34 commit authored and committed by insightlabs38-pixel <insightlabs38@gmail.com>.
