# F19 holdout (frozen before the holdout fetch)

Frozen at the commit that adds this file; nothing below changes after `fetch_f19.py holdout` first runs. The dev
screen (raw/drain-dev.jsonl, raw/fam-drain-dev.jsonl) chose the candidates and thresholds; no holdout byte has
been fetched or looked at.

## Selection (public npm packages; code/fetch_f19.py holdout)
- `ng-mjs` @angular/core `package/fesm2022/core.mjs` 22.2.3, 22.2.4, 22.2.5, 22.2.6, 22.2.7, 22.3.0 (rollback family).
- `pdfw-js` pdfjs-dist `package/build/pdf.worker.mjs` (else `.js`) 5.4.449, 5.4.530, 5.4.624, 5.5.207, 5.6.205,
  5.7.284 (sliding window: prune keep-last 2 after every epoch from epoch 3).
- `e2c-json` electron-to-chromium `package/full-chromium-versions.json` (else `full-versions.json`) 1.5.490-1.5.499
  (alias key per version; one identical same-key re-PUT).
- `swc-node` @swc/core-linux-x64-gnu `package/swc.linux-x64-gnu.node` 1.16.17, 1.16.18, 1.16.20 (~50 MB binaries:
  the windowed encoder path above 32 MiB).
- `npmB` collection: zod 4.6.7, preact 11.2.0, immer 11.2.14, yaml 2.9.1, semver 7.8.6, rxjs 7.8.2 (all files).
- `tgz`: zod 4.6.6, preact 11.1.1, yaml 2.9.0, semver 7.8.5 tarballs. Controls: seed 1901 (16 x 1 MiB random,
  256 x 4 KiB random/repetitive, paired on keys as unrelated overwrites).
- A version whose tarball lacks every listed member is skipped and logged; the rules use what was fetched.
- Trace: code/make_trace.py holdout (seed 1902, 8 epochs), same generator as dev.

## Lanes (unchanged code, binary zeros3-f19b.test, DF32 CLI for drains)
Whole store (with per-epoch snapshots) and per family group (ng-mjs, pdfw-js, e2c-json, swc-node, npmB, ctl):
`cdc`, `ardg` (arrival reverse delta, gate 0.05), `ardstarg` (re-root every retained version, gate 0.05), `epoch`
(DF27 analog). Each final store drained CDC-only (`noopt`) and with optimize (`full`), then read back in full.

## Rules (decided now; PASS/FAIL reported as measured)
- H1 capture: whole-store `ardg` retains >= 40% of the deferred benefit, retained = (S0 - S_ardg,noopt) /
  (S0 - Sopt), at write-time action CPU <= 0.75 x the `cdc` lane's optimize-drain CPU.
- H2 avoidance (predicted negative): the optimize drain after `ardg` costs >= 0.90 x the `cdc` lane's optimize-drain
  CPU (write-time work does not remove deferred work in this architecture). PASS = prediction holds.
- H3 lock-in: per-family `pdfw-js`: `epoch` and `ardg` full drains both end >= 1.05 x the family's Sopt (the dev
  lock-in with history pruning generalizes beyond the esb-elf binary). FAIL = it does not.
- H4 admission: in whole-store `ardg`, every unrelated control overwrite (rnd, small) is gated and no version
  overwrite of ng-mjs, pdfw-js, e2c-json or swc-node is gated.
- H5 exactness: every read-back after every drain of every lane is exact (0 mismatches, 0 read errors, 0 state
  errors).
- H6 re-root: per family, `ardstarg` retains >= 80% on ng-mjs, e2c-json and swc-node (no pruning) at write-time
  CPU <= 1.5 x that family's `cdc` optimize-drain CPU, on at least two of the three.
CPU numbers are single runs on one 4 vCPU host (about +-5%); a rule within 5% of its threshold is reported as such.
