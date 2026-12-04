# F17: global optimization and cross-mechanism synthesis

**Verdict: LIMITED.** Source pin 89cf2f4 (DF29 close); audit branch `audit/df-f7-f14`, this directory only. No writes
to research/next or main. Engine changes exist only as research patches (default off) in `patches/`; ROOTSUITE.

## Answer
Of the cross-layer couplings F17 measured, one is large and two are not. **Which records share a compression
context** is worth more than any other decision tested: letting a cold pack hold several dictionaries and coding each
record with its best one (an uncapacitated facility location, solved exactly over the candidates) cuts real cold pack
bytes 2-41% against 89cf2f4 and 4-25% beyond F15's single COVER dictionary, with no format change. It is a per-pack
decision: it needs no global coordinator. **Dependency lifetime** (a deleted release left as the base of survivors)
is real but workload-specific and per-partition; **scheduler path dependence** (DF27) did not reproduce on the one
reachable family. One joint optimizer over every layer is not justified by these measurements.

## What the bytes say
- **Multi-dictionary cold packs (F17-001).** Production `tier policy cold` + `tier rebalance`, research writer fed an
  exact plan: jsonA -40.5%, npmA -13.8%, mixA -8.8%, binA -2.0%, holdout H17-npm -7.3% vs 89cf2f4; the unmodified
  binary `verify -deep`s every store. Assignment alone vs one COVER dictionary, frozen holdout: H17-npm -3.8%, H17-bin
  -4.2%, H17-mix MIXPCT, H17-json -24.8%. Model totals equal decode-verified bytes; real packs within 0.05% (F17-009).
  Four dictionaries keep 62-100% of the gain.
- **The writer rule is the open problem (F17-002).** The exact plan prices every record with 62-99 candidate
  dictionaries. The frozen cheap rule (codec-space k-means) failed holdout A-H1 (0.976x COVER on H17-npm) and A-H2
  (1.014-1.058x the optimum). Post-holdout: choosing dictionaries on a 5% record sample comes within 0.9-3.4% of the
  optimum at 8-18 trial encodes per record; TRAINSAMPLE.
- **Stranded bases (F17-003, F17-004).** Dev jQuery mirror, oldest 4 of 8 releases deleted: 172,032 vs 147,456 B fresh
  (+16.7%) while the engine's own exact oracle plans 15% lower. Not reproduced on the frozen holdout deletion (B-H1
  FAIL). Screen over deletion subsets: SCREENLINE. A pin-free search start (patch) closes most of it on the screen but
  makes vue rolling retention worse (1.082 -> 1.098x clairvoyant): HOLD.
- **Rolling retention (F17-005).** Eager optimization stays 1.07-1.08x (dev) and 1.02x (holdout) above a clairvoyant
  layout; half of that is journal and metadata (F16-004; deletes grow the journal to 41% of a store, F17-006). The
  incumbency knobs are not the cause; the exact per-partition oracle closes the pack part at 8.6-26x optimize CPU.
- **Refuted / not reproduced:** unit-local base policy (F17-007, removes every delta on version mirrors); DF27 path
  dependence on caniuse-json (F17-008, 0.996x).

No CRITICAL or HIGH finding; no correctness defect found (every multi-dictionary store and every lifecycle survivor
verified). Recommendation (DECISIONS.md): deepen multi-dictionary cold packs with a bounded-CPU writer rule, measured
in the engine with remote cold reads, before any integration; hold the pin-free start until DF30 closes.

## Files
| file | content |
|---|---|
| DECISIONS.md | decision table, honest gap to production, F18 handoff |
| FINDINGS.tsv / .jsonl | F17-001 ... F17-009 |
| IDEAS.md | F17-I001 ... F17-I012 |
| RECONCILIATION.md, HOLDOUT.md | baselines, prior work, hypotheses; frozen holdout rules and results |
| METHOD.md, REPRODUCE.md | formulations, harnesses, lanes; commands for every receipt |
| patches/ | research writer (multi-dictionary), pin-free start, DF27 family subset; see patches/README.md |
| code/, raw/ | harnesses (`zeros3_f17_ctx_test.go`, `zeros3_f17_life_test.go`), solvers, scripts; receipts |

## Why LIMITED
Three couplings measured, not the whole principal question: cache residency, cross-tier placement and remote cost are
not studied. Multi-dictionary planning is offline (Python solver over a full trial-encode matrix); no in-engine
writer, no remote cold read measurement, no crash tests of multi-dictionary staging. Holdout confirms the mechanism
but refuted the frozen cheap rule; the sample-only rule is post-holdout and needs a fresh holdout. Single samples on
a shared 4-vCPU host; DF27 and DF20 GNU families unreachable (403).
