# DF34 · Representation pricing and joint reconstruction economics

**Verdict: DF34_PARTIAL.** One planner change is adopted (root-aware discovery); its gain is real but narrow. The
planner's pricing and search turned out accurate where it matters today (hot packs, small partitions); the large
error is in cold-tier pricing, measured here and handed off rather than built.

## What is exact and what is not
- Hot stores: the plan's predicted saving matches the realized allocation saving within **0.2-0.7%** (dev, F18
  holdout; `raw/attribution.txt`). Records are priced at DEFLATE-6 exactly as the hot pack writer stores them. The
  absolute plan omits ~2.0-2.4 MB of selection-independent metadata.
- Cold stores (LZRC packs with DF33 dictionaries): the same plans realize **25% (dev) and 36% (F18 holdout) less**
  saving than predicted. CDC stores shrink 10-13% when rebalanced cold, delta-optimized stores only 5-6%: delta
  payloads gain little from LZRC + pack dictionaries. Whether this flips any choice is not measured (IDEAS I1).
- Search: against exhaustive enumeration under the same model and constraints, the global search has **zero regret
  on all 46 partitions small enough to enumerate** (<= 65,536 combinations; dev 17/24, F18 holdout 29/39 movable).
  Version partitions are larger and remain unverified (I3; F18-004 found -3.7% there with extra candidates).
  "Exact" here means the modeled objective, not physical bytes.

## Engine changes (`zeros3.go` sha256 07c18cfa...)
1. **Root-aware discovery** (audit F18-010 / N9, `rootCands`): under the default `-order newest`, every older
   version of a key is also offered its key's newest version, which stays CDC and so costs no depth level. Pairwise
   ranking can leave it out for a hub version; the plan then keeps the hub as a second root. Uses the existing key
   index (no per-target scan as in F18's research hook); counted as `discovery.root_candidates`.
2. **Dot MA17-001 (HIGH, correctness):** a maintenance grace period that timed out stayed forgotten, so the next
   pass waited only for operations that entered after it. The pending epoch is now kept and drained first
   (Dot's exact patch; it had been PATCH_READY since 923d85a without a disposition).

## Results (engine under test = DF33 close + N9; `raw/n9.jsonl`, `raw/cold.jsonl`, `raw/holdout34.jsonl`)
| store (final authoritative allocation after the maintained chain) | DF33 | DF34 | change | optimize CPU |
|---|---:|---:|---:|---:|
| F18 dev (ts-js, esb-elf, mime, npm, controls; 154.8 MB raw) | 43,782,144 | 43,782,144 | 0 | 0.94x |
| F18 holdout (vue, react-dom, lightningcss, bcd-json, npm) hot | 37,666,816 | 37,072,896 | **-1.58%** | 0.99x |
| F18 holdout, cold tier | 35,344,384 | 34,828,288 | **-1.46%** | 1.00x |
| F18 holdout2 (three, lodash, rollup, chart, lib.dom) | 4,849,664 | 4,833,280 | -0.34% | 1.09x |
| **DF34 fresh holdout** (frozen; echarts, babel, tailwind oxide, emoji, npm) | 38,899,712 | 38,899,712 | **0** | 1.03x |
| DF34 holdout, cold tier | 37,212,160 | 37,212,160 | 0 | 1.11x |
| DF34 holdout, each of the 4 version families alone | identical | identical | 0 | 0.91-1.14x |
The F18 holdout and holdout2 were already inspected by F18 (they are dev data here); F18's own frozen splits had
confirmed the same gains. On the fresh holdout discovery already shortlisted every root but two, which were encoded
and not chosen. Every lane passed `verify -deep` and read every current and retained version back by SHA-256.
Reads: modeled whole-read cost rises on the F18 holdout (1150 -> 1300 us, depth bound 2 unchanged); the measured
read-back wall did not change beyond noise.

## Negative and set aside
- Lazy exact LZRC pricing was not built: the cold gap comes from pack dictionaries (a pack-level effect), so a
  per-record LZRC price would still be wrong, and the decision impact is unmeasured (I1 gives the experiment).
- F19-I009 (re-plan from CDC for path-dependent incremental states) needs an incremental-state harness (I2).
- The 2^22 exhaustive reference did not finish the dev graph in 6 CPU-minutes; 2^16 is the published bound.

## Qualification
Strict root suite PASS on the final engine with no acknowledgement: 2163 tests, 1919 pass, 244 policy skips
(2 added, none removed, no PASS->SKIP). Targeted race (55 tests: planner, plan cache, online scheduler, maintenance
gate) clean; fuzz (plan-cache entry, auth record), 3/3 mutants killed, reproducible standard-library build, and the
DF33 binary deep-verifies DF34-optimized stores (no format change). The authority-mode gate fails as it did for
DF32/DF33 (pre-existing G1 hook failures); per test it matches the DF33 engine except one flaky test and
TestDF27KeptRecordDepth, traced to the G1 hook retiring a chunk a CDC-authoritative version still names. The DF33 planner
(root candidate disabled) reaches the same broken intermediate state; only its later plans repair it (`raw/authority_gate.txt`, Q-series hand-off).
Details: `raw/qualification.txt`.

Files: `LEDGER.md` (reconciliation, dispositions), `METHOD.md`, `FROZEN.md` (rules + result), `REPRODUCE.md`,
`IDEAS.md` (hand-offs DF35-DF37), `raw/`, `code/` (lanes, attribution, oracle instrument, F18 harness copies).
Limits: one 4-vCPU host; no real cloud, no power loss; page cache not dropped; cold lane is local tiering only.
