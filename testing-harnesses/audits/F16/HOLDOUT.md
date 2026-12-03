# F16 holdout freeze

Frozen before any holdout byte was fetched or read (this file is committed before `fetch_f16.py ... holdout`
runs). Nothing below may change after the fetch; deviations are reported as deviations.

## Inputs (code/fetch_f16.py, `holdout`)
| family | content | kind |
|---|---|---|
| H-npm | rxjs 7.8.1, date-fns 4.1.0, core-js 3.39.0, ramda 0.30.1, yup 1.6.1, prettier 3.4.2, eslint 9.17.0, typeorm 0.3.20 (every file of each npm tarball, one key per file) | small-object collection |
| H-json | @mdn/browser-compat-data 5.6.26, every `*.json` (one key per file) | small-object collection |
| H-ver | three `build/three.module.js` 0.169.0-0.172.0 under one key, oldest first | versioned large object |

No dev input is reused; none of these packages is in the dev panel.

## Configurations (frozen; no tuning after the fetch)
- Engine at 89cf2f4: `TestF16Cost` lanes `v1` and `bin` with maintenance (gc, repack-compress, compact, gc),
  then `code/cold_rebalance.sh` (production cold tier) and `TestF16Measure` on the cold store.
- OT-1 (code/zeros3_f16_ot_test.go as committed at the freeze, plus only bug fixes that a failing
  correctness test demands): `lzrc-perobj-dict` (primary), `flate-perobj`, `lzrc16k-dict`, `flate64k`,
  `lzrc64k-dict`; compaction keeps all versions (`KEEP=0`).

## Metrics
Allocation (`st_blocks*512`, whole store directory), GET/HEAD p50/p99 over every key, open time and heap,
PUT write bytes, verify. Correctness: every GET SHA-256 matches the input; LIST returns every key; Verify passes.

## Acceptance (decided now)
- **C1 (H1/H2, primary):** OT-1 `lzrc-perobj-dict` allocates at least 20% less than the engine cold tier
  (v1 lane) on H-npm and on H-json, and at least 15% less than the engine binary-lane cold tier; with GET p50
  no worse than 1.5x the engine cold store's.
- **C2 (same codec, hot):** OT-1 `flate-perobj` allocates at least 15% less than engine v1 after maintenance
  on H-npm and H-json.
- **C3 (H6):** on H-ver, OT-1 `flate-perobj` is within +-3% of engine v1 after maintenance (CDC, no delta).
  The engine's optimizer (delta) lane is expected to beat both; that is recorded, not excused.
- **C4 (H4):** `lzrc64k-dict` vs `lzrc-perobj-dict`: report the byte gain and the GET p50 ratio; H4 holds on
  the holdout only if the gain is >= 10% and the ratio <= 3x.
- **C5 (H7):** zero content mismatches and zero verify failures in every holdout store.

A claim that fails on the holdout is reported as failed even if it held on dev.
