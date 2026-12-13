# DF90 — portable full and differential bundle processing

Baseline research/next 7359d680 (DF88_COMPLETE). Frozen candidate 7bc7a8e9 (zeros3.go blob 05baf328).
Recovered by a second owner after the first session hit a usage cap (lease df90-685c1045639b expired
unrenewed); its scratch logs, stores and binaries were lost, so every receipt below was re-taken on the
frozen tree. Earlier panel numbers in STATE history (a smaller "go" corpus) are not reproducible and not used.

**Cost map (pin).** Export was serial and DEFLATE-bound; import was syscall-bound (one loose file, fsync and
rename per chunk and per manifest); readers decoded and hashed chunk records on one goroutine.

**Retained changes (zeros3.go, bundle section).**
- Export: chunk records are read, verified and coded by bounded workers (≤8, 64 records in flight) and
  emitted in digest order by one writer; a failing writer stops and settles every worker.
- Import: when the store already packs small objects, is at the compressed-pack level and the payload reaches
  the direct-pack size, new chunks are staged into packs holding each record's verified bundle coding; the
  staged pack is re-read and hashed before publication. In segment-level stores small manifests become inline
  records committed in groups. Base proofs and existing-copy checks run on bounded proof workers.
- Readers (inspect/verify/import) decode and check chunk records on workers with in-order delivery.

**Closure repairs made in recovery.** (1) The first owner's export carried any stored DEFLATE pack record in its
stored coding. Pack records come from older encoders (compress/flate small records before DF44), carries and
imported bundles of other exporters, with no producer provenance, so `-compression auto` output depended on
store history, breaking BUNDLE_FORMAT.md's layout-independent determinism. Reverted (every chunk is coded by
the exporter); `TestDF90ExportCanonicalAcrossStoreHistories` fails on the old code and passes now (packed,
maintained-by-another-encoder, imported canonical and imported other-encoder stores; auto and off).
(2) Packed import raised a fresh store to the compressed-pack level, and inline manifest batches committed
mid-stream recorded manifest features before the stream was verified (a rejected import could change
FORMAT.json). Now packs are used only where the store is already at that level, and a mid-stream batch whose
features are not yet recorded spills to manifest files. `TestDF90ImportFormatEffects` covers fresh, packed,
compressed and segment stores (with/without features), full and delta, success and truncated/damaged imports.
The contract text is restored ("an import never raises the store format level"); 8 of the first owner's 9
`useLooseLayout` pins on existing tests were removed (they pass unmodified); the one kept,
TestBundle_PartialOverlapImportsOnlyMissingContent, counts loose files in a store an ordinary write already
raised, and has a packed twin.

**Confirmation (raw/panels, code/final_panels.sh, code/panel.sh).** Corpora built fresh: Go 1.25.0→1.27.0
`src` (11k/12k files), the same store recompressed (`repack -compression auto -recompress`), Python 3.12→3.13
stdlib. Pin vs candidate, rotated, two runs each (A/A spread ≤10% except fresh-store imports). All 16 arms rc 0;
every artifact and every imported snapshot root is byte-identical between pin and candidate.

| go, segment-level dest (s, mean of 2) | pin | DF90 |
|---|---|---|
| full export / verify | 2.09 / 0.51 | 0.72 / 0.27 |
| import empty / populated | 2.83 / 2.40 | 0.38 / 0.38 |
| thin export / changes-only import | 1.34 / 2.17 | 0.60 / 0.45 |
| imported store (d1) kB / files | 258144 / 24485 | 40956 / 12 |

Recompressed go: export 2.46→0.91 s, import 3.03→0.39 s. Python: export 0.80→0.24 s, import 0.52→0.10 s.
Fresh (never written) destinations keep the pin's loose import (3.4 vs 3.4 s), by the format contract.
CPU per export is unchanged (parallelism, not less work); import peak RSS rises 34→56–69 MB (staged pack and
proof workers, bounded).

**Tests.** zeros3_df90_test.go (15 tests). Frozen-tree focused regression (bundle, delta, rep-bundle,
direct-pack life, FB09/FB11, snapshot, producer identity; 160 tests): native 157 pass / 3 skip / 0 fail,
ZEROS3_G1_RETIRE_ALL 157/3/0 (raw/final-native.txt, raw/final-retire.txt); targeted -race on DF90 and the
parallel reader/export paths clean (raw/final-race.txt). validate.sh fast/authority are run by the DF89–90
integrator on the integrated tree, not here.
