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
