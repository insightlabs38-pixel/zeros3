# DF45-DF48 handoff (end of the initial longevity campaign)

## Implemented contracts (in zeros3.go, qualified at each close)
| batch | what survives a transition | identity / trust domain | lifetime and purge |
|---|---|---|---|
| DF45 | plan cache entries across rebuilds/upgrades | per-kind producer digest (static closure, declared boundaries), toolchain, target, build settings; `vcs.modified` falls back to executable | byte budget, rank displacement; entries of deleted content live until a complete pass (D45-I7 open) |
| DF46 | cold LZRC records and dictionaries across repack | record = f(bytes, dictionary stream, block size); every copy decoded and digest-checked, publish verifies again | content-stable order (`packLead`); keep rule by family retention |
| DF47 | DEFLATE/raw/preset records across hot/warm repack | record = f(bytes, coder[, preset context]); verified copies | live-cover rule: a kept context holds only bytes of live records (repaired DF46 retention of deleted bytes) |
| DF48 | verified manifest closures across online marks | closure = f(manifest bytes named by SHA-256); in-process only; scheduled passes only; 1/8 re-read per mark | rebuilt by every mark from live manifests, forgotten on prune, dropped on any issue, compact arena, 64 MiB budget |
| DF48 | dirty-gate inputs | tier policy file stamp; staging-file due time | negative gate only: permission to do nothing |

## Hypotheses not adopted / open (with the discriminating experiment)
- O(changes) maintenance (D48-I1/I2): after the memo, a scheduled pass is still O(roots + pack records). Key
  closures by (manifest, authority record generation, representation root) and diff namespace generations;
  oracle = full scan at every epoch (TestDF48MemoMarkMatchesFullScan pattern). Measure at 10^6 roots.
- Precise purge (D48-I3, D45-I7): prune purges every serving cache wholesale before each pruning pass; evict only
  the pruned closures (the memo holds them) and measure warm GET p99 after pruning passes.
- Cold dictionary longevity (D47-I1): lifetime-aware dictionary training; the live-cover contract makes churned
  dictionaries die; measure kept-dictionary rate and cold CPU vs nocarry over 8 epochs.
- Framing bytes (D47-I4 / D44-I1): digest stored twice per small record (format change, fenced).
- Plan-cache producer narrowing for F/K/L/N (D45-I2), GDS admission (D45-I6).
- Streaming protected-set check (D43-I8): unchanged since DF43; all roots validated before any delete.

## Cache lifecycle economics measured
- DF48 memo: h48/h48b report scheduled-pass CPU, allocation and resident heap per family (README); memory is the
  price (~200 B per manifest after the compact layout), bounded by the budget; explicit passes unchanged.
- DF45: compatible upgrades 0.38x optimize CPU; DF46: repeat cold maintenance 0.164x (with retention defect later
  repaired by DF47, which returned cold churn to re-encode cost); DF47: warm CPU 0.77-0.87 where records copy.

## Debts carried
- FB03 hook-only flake (`TestFB03_ConcurrentSinksLinearizable`), acknowledged DF40-DF47; D47-I7 test-only race.
- Historical identity violations before Q1 (not rewritten). No compatibility debt from DF48 (no format change).
- No real-cloud or WAN lane in DF45-48; remote paths unchanged by DF48.
