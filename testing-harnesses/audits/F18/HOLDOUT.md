# F18 holdout freeze

Written 2026-12-04T02:39Z, before any holdout input was fetched or opened and before any F18 measurement existed
(only the dev split had been fetched: code/fetch_f18.py dev, 154,827,073 B, 2,502 objects).

## Selection (code/fetch_f18.py, split `holdout`)
No family below is used in the dev split; none was used by F15-F17 (checked against their fetch scripts; F15 used
vue 3.5.13 inside the npmB collection, not vue's dist file as a version family).
- **vue-js** (V): vue `package/dist/vue.global.js` 3.3.4, 3.3.13, 3.4.15, 3.4.38, 3.5.0, 3.5.13.
- **rdom-js** (V): react-dom `package/cjs/react-dom.development.js` 17.0.0, 17.0.1, 17.0.2, 18.0.0, 18.1.0, 18.2.0, 18.3.1.
- **lcss-node** (V): lightningcss-linux-x64-gnu `package/lightningcss.linux-x64-gnu.node` 1.25.1, 1.26.0, 1.27.0,
  1.28.0, 1.28.1, 1.28.2 (Rust shared object).
- **bcd-json** (V): @mdn/browser-compat-data `package/data.json` 5.6.0, 5.6.5, 5.6.10, 5.6.15, 5.6.20, 5.6.25.
- **npmC** (C): every file of rxjs 7.8.1, validator 13.12.0, yup 1.6.1, esprima 4.0.1, acorn 8.14.0, katex 0.16.18.
- **tgz** (C): vue-3.5.13, react-dom-18.3.1, rxjs-7.8.1, katex-0.16.18 registry tarballs.
- **rnd** / **small** (C): 16 x 1 MiB and 256 x 4 KiB (half random, half a repeated 64 B word), seed 1802.

Wire files are checked against the registry digests; object SHA-256s go to manifest-holdout.tsv at fetch time.

## Acceptance
Rules are appended below with a timestamp before the holdout fetch. Results are reported whatever they are; a
deviation (missing version, fetch failure, rule change) is recorded here before measurement.

## Acceptance rules (frozen 2026-12-04T03:57Z, before the holdout fetch)

Workload: `code/fetch_f18.py holdout`, ingested once with `TestF18Ingest`; every lane copies that store and runs the
maintenance chain of METHOD.md with `TestF18Read` (`F18_READ_REPEAT=3`). Same host, lanes strictly sequential.
Lanes: cdc (no optimize); default (`zeros3-base`, CLI defaults: GOGC 25, 192 MiB soft limit); limoff (`zeros3-base`,
`GOMEMLIMIT=off`); adapt (`zeros3-adapt`, CLI defaults); loc32 (`zeros3-base`, `GOMEMLIMIT=off -locality 32`);
gloc (`zeros3-gate`, `GOMEMLIMIT=off ZEROS3_F18_GATE=loc`); est1 (`zeros3-gate`, `GOMEMLIMIT=off
ZEROS3_F18_GATE=est1`); cand1 (`zeros3-base`, `GOMEMLIMIT=off -candidates 1`); prevN and nextN (`zeros3-hook`,
`GOMEMLIMIT=off`); union (`zeros3-gate`, `GOMEMLIMIT=off ZEROS3_F18_ADDNEXT=4`: default discovery plus the 4
nearest newer same-key versions). Per V family, a store holding that family alone with lanes cdc, default, loc32
(`zeros3-base`, `GOMEMLIMIT=off`), nextN (`zeros3-hook`) and addnext4 (`zeros3-gate`); pricing (`TestF18Price`,
`F18_FAMILIES` = the four V families) and the chain model. External controls:
`code/controls.py` and `code/restic_lane.sh` on the holdout split. "Same plan" = same number of changes and same
planned bytes in the optimize report; "same final" = final authoritative allocation within one 4 KiB block.
Every lane must pass `verify -deep` and read every object back exactly, or it fails whatever rule it serves.

- **H-1 (soft-limit thrash, F18-001):** default and limoff give the same plan and the same final; default optimize
  CPU >= 2.0x limoff. If the optimizer's peak heap stays below the 192 MiB limit, H-1 fails and that bounds the
  operating region.
- **H-2 (adaptive limit patch):** adapt gives the same plan and the same final as default; optimize CPU <= 1.15x
  limoff; peak RSS <= 1.05x limoff.
- **H-3 (one locality):** loc32 final <= 1.005x default final and optimize CPU <= 0.75x limoff. gloc final <= 1.005x
  default and CPU <= 0.85x limoff.
- **H-4 (cheap candidate choice is not enough):** est1 and cand1 each keep < 90% of default's reduction vs cdc
  (prediction from dev: 69% and 63%). A lane keeping >= 90% reverses the dev conclusion.
- **H-5 (orientation):** nextN final <= 0.95x prevN final.
- **H-6 (chain model):** for every V family, the model's depth-2 optimum with the newest version a root is
  <= 1.03x the unconstrained depth-2 optimum.
- **H-7 (search misses feasible plans, F18-004):** in a per-family store, nextN's candidates are contained in
  addnext4's (the same encoder prices the same pairs), so nextN's plan is feasible for addnext4's search. The search
  defect generalizes if, in at least one of the four V families, nextN's planned objective is below addnext4's by
  >= 0.5% of addnext4's. Prevalence (how many of four) and each gap are reported. No family with a gap leaves F18-004
  as one dev instance (PROBABLE, not generalized).
- **H-8 (union does not hurt):** union final <= 1.005x default final on the whole store.
- **Reported, not rules:** restic and zstd/xdelta3 chain controls beside the engine lanes (dev: engine default
  final 0.65x restic; per-family engine store 1.2-1.6x a zstd `--patch-from` chain).

## Second holdout (H2), frozen 2026-12-04T04:20Z before it was fetched (commit before the fetch)
Why: the forced-root candidate (`ZEROS3_F18_ADDROOT`) and the level-start search (`ZEROS3_F18_LEVELSTART`) were built
after the first holdout's results were seen, so that holdout cannot confirm them. H2 is new, untouched input.
Selection (before any byte was read; registry version lists checked only for existence): five version families of
public npm packages that F18 has not used, no version or file shared with dev or holdout, chosen for kind coverage
(JavaScript bundles, TypeScript declarations, a native binary), not for expected effect: three-js
(`three` build/three.module.js 0.160.0, 0.161.0, 0.162.0, 0.163.0, 0.164.1, 0.165.0), lodash-js (`lodash` lodash.js
4.17.4, .10, .11, .15, .20, .21), rollup-node (`@rollup/rollup-linux-x64-gnu` rollup.linux-x64-gnu.node 4.20.0,
4.21.0, 4.22.0, 4.24.0, 4.27.0, 4.28.0), chart-js (`chart.js` dist/chart.umd.js 4.4.0-4.4.4, 4.4.7), tsdom-dts
(`typescript` lib/lib.dom.d.ts 5.0.4, 5.1.6, 5.2.2, 5.3.3, 5.4.2, 5.5.2). Fetch: `code/fetch_f18.py corpus holdout2`.
Lanes (`code/run_holdout2.sh`), one per-family store each, binary `zeros3-gate` (sha256 437dd0e5...), `GOMEMLIMIT=off`,
read-back with 3 repeats: cdc, default, addroot (`ZEROS3_F18_ADDROOT=1`), lstart (`ZEROS3_F18_LEVELSTART=1`), both.
Every lane must pass `verify -deep` and read every object back exactly. Evaluation: `code/holdout2_eval.py raw`.
- **R2-1 (no harm):** in every family, addroot, lstart and both final <= 1.005x that family's default final.
- **R2-2 (level start):** lstart final <= 0.995x default final in at least 1 of 5 families (prevalence reported).
- **R2-3 (forced root):** addroot final <= 0.995x default final in at least 1 of 5 families (prevalence reported).
- **R2-4 (cost):** both's optimize CPU summed over families <= 1.10x default's.
- **R2-5 (net):** both's final summed over families <= default's.
A failed R2-2 or R2-3 leaves that mechanism at one split (exploratory evidence only); a failed R2-1 or R2-4 rejects it
as a default as built.

## Results (appended after evaluation; the rules above are unchanged)
Holdout 1 (`python3 -I code/holdout_eval.py raw`): H-1 PASS (5.78x), H-2 PASS (adaptive 1.06x no-limit CPU, identical
bytes), H-3 FAIL for locality 32 (+0.53%) / PASS for the estimate-chosen locality (+0.49%), H-4 PASS (keeps 81-82% < 90%: H-A refuted),
H-5 PASS (0.901), H-6 FAIL (+5.0%, +8.6%), H-7 FAIL (0 of 4), H-8 PASS (-1.58%). Every lane exact.
H2 (`python3 -I code/holdout2_eval.py raw`): R2-1 PASS, R2-2 FAIL (rollup-node -0.21% only), R2-3 PASS (three-js
-3.81%), R2-4 PASS (1.039x), R2-5 PASS (0.9950). Every lane exact.
