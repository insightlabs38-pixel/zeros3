# DF34 frozen confirmation rules

Written 2026-12-04T11:14Z, before any input of split `df34` was fetched or opened.

## Holdout (code/fetch_df34.py df34)
Families no batch or audit has used (checked against every fetch script in deep-frontier/ and both audit branches):
- **ech-js** (V): echarts `package/dist/echarts.js` 5.4.3, 5.5.0, 5.5.1, 5.6.0, 6.0.0, 6.1.0.
- **bab-js** (V): @babel/standalone `package/babel.js` 7.25.9, 7.26.0, 7.26.9, 7.27.0, 7.28.0, 7.29.0.
- **tw-node** (V): @tailwindcss/oxide-linux-x64-gnu native module, 4.0.0, 4.0.5, 4.0.9, 4.0.14, 4.1.0, 4.1.4.
- **emoji-json** (V): emoji-datasource `package/emoji.json` 15.0.0, 15.0.1, 15.1.0, 15.1.1, 15.1.2, 16.0.0.
- **npmE** (C): every file of highlight.js 11.10.0, immutable 5.0.3, mobx 6.13.5. **tgz** (C): echarts 5.6.0,
  highlight.js 11.10.0 tarballs. **rnd** / **small** (C): seed 3401 (F18 control shapes).
A missing version or member is skipped by the script and recorded here as a deviation before measurement.

## Lanes
Engines: `base` = DF33 close engine (9fc3850); `df34` = the DF34 engine under test. Same host, lanes strictly
sequential, F18 maintained chain (`code/engine_lane34.py`: optimize -apply, gc, repack -recompress, compact, gc,
verify -deep), then every current and retained version read back and compared with its SHA-256 (TestF18Read).
Stores: the whole split in one store (mixed), and one store per V family. Cold lane (`DF34_COLD=1`) on the whole
store: tier init cold, current+history -> cold, rebalance -apply, gc, verify -deep, read back.

## Rules (mechanism under confirmation: forced-root discovery, N9 / F18-010)
- **R1 bytes, whole store:** df34 final authoritative allocation (no plan/remote cache) <= base + 4 KiB.
- **R2 bytes, per family:** no V family store grows by more than 4 KiB; reported per family.
- **R3 cold:** whole-store cold final allocation df34 <= base + 4 KiB.
- **R4 CPU:** df34 optimize CPU <= 1.15x base on the whole store (F18 measured 1.04-1.11x).
- **R5 exactness:** every lane passes verify -deep and reads every version back exactly; any failure fails all rules.
Reported, not rules: size of the gain, encodes, read wall, rebalance CPU. A mechanism adopted after this
freeze needs its own fresh split.

## Result (appended after the run; raw/holdout34.jsonl)
Fetch: every listed version and member present, no deviation (raw/manifest-df34.tsv). Engine under test: the N9
discovery change only (binary built from 9fc3850 + N9; the later MA17-001 gate fix touches no planner code).
| rule | base | df34 | verdict |
|---|---:|---:|---|
| R1 whole-store final allocation | 38,899,712 | 38,899,712 | PASS (equal) |
| R2 per family final (ech/bab/tw/emoji) | 1,384,448 / 1,351,680 / 3,485,696 / 241,664 | identical | PASS |
| R3 whole-store cold final | 37,212,160 | 37,212,160 | PASS (equal) |
| R4 optimize CPU, whole store | 60.2 s | 61.9 s (1.03x) | PASS |
| R5 verify -deep + 1,978 versions read back (every lane) | pass | pass | PASS |
Reported: the gain is zero on this split: discovery already shortlisted every root except 2 (tw-node), and those
were encoded (encodes 2,433 -> 2,439) but not chosen.
