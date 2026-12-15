# DF111 · Managed executable representations (DEX kind 11, CLR kind 12)

**Verdict: DF111_EFFECTIVE.** Default: the optimizer no longer builds stored-group DEX/CLR candidates (never selected,
8 stores); opt-in (`-executables`, archive): a managed canonical stream that deltas across versions (DEX held-out −16%
store). Baseline research/next `a3312015`; integrated with DF110 and published (tested `ee9a1a71b`: fast and authority
PASS, [qualification](raw/qualification.txt); combined-build remeasure: [interaction](raw/interaction-df110.txt), DF110's
Huffman-only pack fallback leaves managed streams unchanged and the dev-dex gain at −14.8%). Corpus ([fetch](code/fetch.sh), [fetch2](code/fetch2.sh), [sha256](raw/corpus.sha256),
[2](raw/corpus2.sha256)): F-Droid APK `classes*.dex` (DEX 035/037) and NuGet `lib/*/*.dll`; dev = fdroid, k9, netguard
+ Newtonsoft, Serilog, Extensions.Primitives (3 versions); held-out = connectbot, kdeconnect, markor, antennapod +
Dapper, NodaTime (3 versions); ho2 = ffupdater, kdeconnect, markor (8–10 versions) + Dapper, NodaTime (10).
Stores: [lab](code/zeros3_df111lab_test.go.txt) put, optimize, online maintenance, compact, `K` = compact with every
loose chunk packed; every version read back exactly, `verify -deep` ([builds](raw/builds)).

## Findings (baseline)
- Stored-group reps (4 KiB components, identity-coded references) were built for every DEX/MZ object and selected
  **0 times** (dev + held-out × default, archive); deltas win. They cost a third to half of optimize CPU and staged
  7.6× (CLR) / 2.2× (DEX) their input in spool files ([probe](raw/probe)). First-sight components compress 12–22% worse.
- Their mechanism works on the *stream*: windowed delta of consecutive versions' component streams vs raw files,
  compressed: dev-clr 0.19×, dev-dex 0.17×, ho-clr 0.69×, ho-dex 0.34×, ho2-clr 0.63×, ho2-dex 0.15× ([pairs](raw/probe)).
- Range reads of a kind-11/12 record decode the whole file; the read model priced it as linear components.

## Engine changes
- **No stored-group candidates in the global optimizer** (`noManaged`; put-time representations and legacy reads unchanged).
- **Managed canonical stream** (recipe `MGS1`, store feature `mgdstream`, fenced): with `Executables` a DEX or CLR
  (PE with a CLI header) gets a canonical option whose body is its component stream; the stream node deltas like
  DF109's. Decode verifies the stream digest; the table bounds counts and lengths. Read model: whole decode,
  0.08 µs/B (measured 0.04 DEX, 0.11 CLR) for fresh and kept options; not built where `ReadWeight`×0.08 ≥ 1 (mixed, hot).
- **Memory-first reference spools** (≤32 MiB, compact records, spill to the old files): staging writes → ~0.
- **Keyed prefix index** (8-byte keys, same results): decode −31/−34% DEX, −18/−4% CLR; encode −9..−13% ([probe-c3](raw/probe)).

## Results (`K` state, MB; CPU s)
| store | packs arc → DF111 | total alloc | optimize CPU |
|---|---:|---:|---:|
| dev-dex | 24.70 → **20.88** | 32.24 → 31.12 | 60 → 184 |
| ho2-dex | 41.39 → **31.61** | 70.38 → **59.17** | 207 → 360 |
| ho-dex | 28.47 → 27.85 | 39.69 → 40.46 | 94 → 236 |
| dev-clr / ho-clr / ho2-clr | 2.85 → 2.50 / 5.77 → 5.71 / 1.79 → 1.88 (0 selected) | 7.68 → 7.25 / 7.14 → 7.01 / 5.11 → 5.20 | 25 → 46 / 6 → 11 / 16 → 19 |

Default policy, same plans: CPU dev-clr 19.0 → 12.8, dev-dex 50.2 → 38.2, ho-clr 4.9 → 3.0, ho-dex 66.9 → 55.8;
wall −42..−57%; temp writes 143 → 4, 226 → 14, 40 → 1, 267 → 14 MB.
Reads ([reads](raw/reads), page cache dropped, 2 interleaved rounds): DEX stream 4 KiB p50 260–400 ms vs 2 ms,
whole 200–400 vs 16–25 ms; CLR 4 KiB 20 ms vs 0.5–0.8 ms. Warm reads pay the decode again (no cache added).

## Negatives and limits
- Sparse managed decode closed: identity inputs (ID tables, string data, type lists) are 36.6% of DEX bytes, so a
  range decoder stays within ~2.7× of a whole decode. CLR stream wins on no held-out family; it is kept (planner-chosen).
- DEX 039+/041 containers were not in the corpus; the parser refuses header sizes ≠ 0x70 (v41) and falls back.
- Plan cache grows with stream plans (+1.4–2.7 MB); ho-dex nets +1.9% total. Cut size 4 KiB vs 64 KiB: ±2%.
- Old binary refuses an `mgdstream` store, files unchanged ([oldreader](raw/oldreader.txt)).

Tests: `zeros3_df111_test.go` (spool spill equivalence, prefix-index differential, CLI sniff, stream bounds, archive
lifecycle with reclaim/reopen/ranges/convergence/delete, mixed skip, feature negotiation).
