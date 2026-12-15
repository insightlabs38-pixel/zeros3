# DF109 · Reversible native executable normalization

**Verdict: DF109_EFFECTIVE on the opt-in `-executables` path (kind 15); not a default.** Baseline research/next
`4064266c`; integrated with DF108 and published (tested `c6240416f`: fast and authority PASS, [qualification](raw/qualification.txt)). Corpus ([raw/corpus.sha256](raw/corpus.sha256), [fetch](code/fetch.sh)): dev = Go 1.25.0/1.25.4/1.26.0
`compile, link, vet, go` for linux and windows amd64 (unstripped, 24 objects, 322 MB); held-out = terraform
1.9.0/1.9.1/1.10.0 linux and windows (stripped, 6 objects, 546 MB). Stores: archive profile, optimize + online
maintenance + compact, every version read back exactly and `verify -deep` ([code/build.sh](code/build.sh)).

## Engine changes (kind-15 table version 2, store feature `exepcln`, fenced; v1 tables still read)

- **Go function table column coding.** functab and `_func` offset cells (entry, name, pc tables, CU, pcdata,
  funcdata) become differences from the column's previous value by an exception-free bijection; 64 KiB
  checkpoints let ranges start mid-table. Coded only when the records are laid out as the linker writes them
  (8-byte aligned, contiguous); the table is no longer scanned for pointer words (that rewrote `_func` fields).
- **Section-relative operands.** A RIP-relative operand whose target is no unit but lies in an allocated non-code
  section stores section index + offset (stripped binaries name no data). The table carries the section list.
- **PE exception table** (data directory 3) coded by the same columns.
- **Exact exception pass.** Raw-left slots are checked against the final canonical bytes, as the decoder sees
  them (a slot overlapping a later rewritten one misdecoded on real binaries; BCJ's "protected byte" case).
- **Pairing.** Discovery pairs normalized streams only with streams and raw images with raw objects (two
  windowed tries went to streams that cannot help a raw image).
- **Ranged kind-15 bases.** A delta over a kind-15 record read it by range instead of materializing it.

## Results ([raw/builds](raw/builds), [reads](raw/reads-summary-fixed.txt), [probes](raw/))

| archive store | packs MB | plan cache MB | optimize CPU s | optimize writes MB |
|---|---:|---:|---:|---:|
| dev generic / B9 exe / **DF109** | 52.36 / 50.61 / **50.48** | 47.2 / 51.4 / **24.8** | 289 / 449 / **284** | 92 / 683 / 678 |
| held-out generic / B9 exe / **DF109** | 64.87 / 96.82 / **47.17** | 31.8 / 27.5 / **15.8** | 272 / 298 / **240** | 92 / 1078 / 1217 |

Held-out storage −27.3% vs generic and −51% vs B9 (B9 made terraform stores 49% larger). Pairwise in-memory
model ([probe-candidate](raw/probe-candidate.txt), [secrel](raw/probe-secrel-rip.txt), [pdata](raw/probe-pdata.txt)):
terraform point release raw delta 15.8 MB → B9 13.2 → DF109 7.8 (ELF; PE 15.6 → 12.9 → 7.3); dev point releases
0.49–0.54× raw; minor releases 0.76–0.85×. Default (mixed) profile: kind 15 is never selected (latest versions stay
CDC); `-executables` there only costs CPU (383 vs 202 s), unchanged.

Reads, generic vs DF109 archive (page cache dropped, two interleaved rounds, ms mean): held-out cold 4 KiB 3.7 vs
5.4 (p50 3.0 vs 2.3, p99 14 vs 56), 64 KiB 2.9 vs 7.3, 1 MiB 18.6 vs 28.9, whole 1539 vs 1404; dev 4 KiB 3.2 vs
4.2, whole 184 vs 221. Before the ranged-base fix the dev candidate's cold 4 KiB mean was 13.7 ms (p99 149).
Profile: two thirds of a sparse read is the windowed delta of the canonical stream; unit-table load,
function-table checkpoint decode and slot restore are 14–18% each.

## Negatives and limits

- Not adopted as an archive default: optimize writes 7–13× (canonical streams staged per pass, uncached),
  sparse reads 1.3–2.5× on held-out, RSS ~4.2 GB. Gains concentrate where layout shifts dominate.
- An other-key candidate rule (cross-target streams) changed nothing on these stores and was removed.
- Non-Go ELF/PE (C, Rust) are refused before normalization (no Go function table) and take the generic path.
- Pointer-word normalization alone is ±1% ([probe-variants](raw/probe-variants.txt)); kept, minus the function table.
- Self-built variant histories (changed build metadata) were not run: that step was blocked in this session.
- Solid xz -9 reference ([raw/solid-xz.txt](raw/solid-xz.txt), not an online-equivalent baseline): dev 44.75 MB
  (DF109 packs 50.48), held-out 107.93 MB (DF109 47.17; xz cannot reach across 90 MB images).

Tests: `zeros3_df109_test.go` (exactness on built ELF/PE, coding bijection, table bounds and fuzzed tables,
lifecycle with legacy v1 + v2 stores, reclaim/reopen/verify/delete/convergence, transfer negotiation, ranged
bases, pairing); all 30 corpus binaries exact ([corpus-exact-all](raw/corpus-exact-all.txt)); the baseline
binary refuses an `exepcln` store and leaves it untouched ([oldreader](raw/oldreader.txt)).
