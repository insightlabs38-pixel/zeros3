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
