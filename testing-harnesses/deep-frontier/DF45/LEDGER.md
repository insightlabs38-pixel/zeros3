# DF45 LEDGER

## Claim
- Run token: 9389d1c40ec4b8d23f9b50a115fa4455
- Claimed: 2026-12-06T18:49:18Z, lease until 2026-12-06T19:34:18Z
- Source: research/next f59a37a6 (DF44 close, DF44_PARTIAL), engine 37dd5920
- Frozen main: 2ac9caba60cc050a595cefef7b791aa718803c0e (untouched)

## Reconciliation (18:49-19:00Z)
- Predecessor: DF44 close `DF44_PARTIAL` f59a37a6 (engine 37dd5920, test binary 05f2440b); root-qualify 2258 =
  2010 pass + 248 skip; authority 1901 + 237, native 109 + 11, G1 PASS. DF42-DF44 are completed predecessors.
- Read: DF24 plan-cache design (zeros3.go), DF28 eviction/space gate tests, F20 README/DECISIONS (D3-D12)/IDEAS
  (I003-I023)/kindvalue (audit/df-f7-f14 b965e7f6, F21 close). F20 patches not applied (research only).
- Live cache: on disk (`plan-cache/`), kinds F D E P L R S N (+ key-only C K O), every key bound to SHA-256(exe).

## Decision ledger
- D45-D1 (19:00Z): the principal mechanism is a sound per-kind identity, not release flags. Original hypothesis
  (F20 D3): a static closure digest per kind. F20 found it 77% of declarations and identical across kinds.
- D45-D2 (19:05-19:20Z, screening `code/closure`, `raw/phaseA/screen-rta`): name-based closure 86%; CHA 89%
  (io.Reader dispatch reaches every decoder); with content-read boundaries + RTA + reviewed escapes P falls to
  8.7%, then 6% with field-sensitive structs (struct field additions had moved P at nearly every release).
  Revised hypothesis: a kind can be trusted when its closure is narrow and every escape is reviewed.
- D45-D3: rgGraph.comp and deltaShell stay inside P's closure: comp's PriceCurrentStorage branch writes the
  prices a P entry stores (cutting them would be unsound).
- D45-D4: F, K, L, N keep the executable identity (15 unreviewed escapes; F20 value ~6%); recorded as D45-I2.
- D45-D5: build binding = toolchain, target, build settings except VCS, -trimpath, -buildmode; vcs.modified=true
  keeps the executable identity. Embedding the source for a runtime self-check deferred (D45-I5).
- D45-D6: Phase C = F20-I008's kind-ranked displacement, natively; kind letter in entry names. GreedyDual-Size
  deferred (D45-I6). Generation rollback window not adopted (D45-I4: it changes DF28's F10-001 contract).
- D45-D7: `path` probes are not producer roots (existence checks schedule work only); otherwise warmVerify
  would tie D/E to the encoder.

## Milestones
- 19:20Z checkpoint ec7a6e22: producer identity + guard test. 19:35Z 59ea0ab1: value admission + harness.
- Phase A retrospective (final analyzer, `raw/phaseA/retro-final*`): consecutive DF24->DF44 releases at which a
  kind keeps its identity: P/O 8/20, R/S 14/20, C 13/20, D/E 11/20, F/K/L/N 0 (executable: 0/20 for all).
- Dev timeline (`raw/dev`, 3 runs): plans identical in every lane at every epoch; verify -deep clean. Compatible
  upgrades (epochs 7, 12): prod/exe 0.17-0.23. Whole timeline 0.68-0.83. 1 MiB budget: value 0.65-0.70 of refuse.
- Frozen (FROZEN.md) before the holdout fetch; R3/R6 margins widened from the draft after dev3 showed +-15%
  single-epoch noise (no holdout data existed).
- Frozen candidate: zeros3.go d5c43ca076e2897e (this commit)
- h45 holdout (19:43-19:53Z, `raw/h45`, binaries from the frozen candidate d5c43ca0, `variants.sha`): 15 lanes,
  M = 1 MiB. ALL PASS: R1 exact (15 lanes, every epoch, verify -deep clean); R2 0.380; R3 0.930; R4 (P 0/27 at
  the producer change, 0 misses at 7 and 12, every rep); R5 0.846 (off 1.62x prod); R6 0.926; R7 0.683; R8 1.012.
- Post-holdout (labeled, 19:55-20:05Z): rgNonZeroJSON decodes numbers exactly (UseNumber; two integers above
  2^53 could share a key); the mutation test analyzes its variants 3 at a time (54 -> 16 s wall, 1.2 GB peak);
  comment wrap and source-map renumbering. Real-process SIGKILL check (`raw/crash/killtest.json`): 23 kills in 30
  plan passes (default and 1 MiB budgets, cold and warm), every next pass equals the cache-off oracle plan, 0
  corrupt, verify -deep clean; DF44 binary (9216c844) optimizes -apply and deep-verifies the DF45 store, and DF45
  again after it.
- Final engine candidate for qualification: zeros3.go 788574f6794ea583

## Qualification (engine 788574f6, test binary 2f49619b, production binary edce28cf)
- fast PASS (92 s; `raw/fast`). Root-qualify (strict, full) PASS 20:02-20:13Z: 2265 = 2017 pass + 248 policy
  skip; +7 DF45 tests, none removed, no PASS->SKIP (`raw/qual/added-removed.txt`); costs-normal(.meta).json and
  baseline-normal.tsv refreshed from this run. TestDF28PlanCacheUpgrade premise changed (any new executable ->
  a toolchain identity change); invariant kept, TestDF45UpgradeKeepsProducerKinds covers the new premise.
- Authority PASS 20:14-20:37Z: hook 1908 pass + 237 skip, native 109 + 11 (reused under the identical binary);
  no acknowledgement needed; g1_ledger exit 0 (295 tests, 36 invariants). `raw/authority`.
- Race (t1run, 24 selected: DF24, DF28, DF45 behavior tests): 21 pass, 3 skip, 0 fail (`raw/race`).
- Static (`raw/static.txt`): gofmt/vet clean, std only, reproducible -trimpath 8c068eb2; f59a37a6..HEAD all
  insightlabs38-pixel, no trailers. Fuzz NOT RUN (no new parser/format).

## Close (20:45Z)
- Verdict DF45_EFFECTIVE. Adopted: per-kind producer identity (generated closure digests + guard test, build
  binding, policy normalization) and kind-ranked value admission. h45 frozen rules R1-R8 all PASS.
- Unresolved (IDEAS): prices inside P (I1), F/K/L/N boundaries (I2), D/E width (I3), rollback window (I4),
  untested `-buildvcs=false` builds trust the table (I5). main 2ac9caba untouched. Successor not launched.
