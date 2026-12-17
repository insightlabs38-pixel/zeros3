# DF36 frozen confirmation rules (committed before any holdout measurement)

Frozen at candidate engine `zeros3.go` sha256 d3a4075183e2ea1c... (commit 4d3df7a5); incumbent = DF35 close
`fc57e7b` (engine fa8c935a...). The mechanisms have no tuned parameters; the holdout tests generality, not a setting.

**Holdout:** DF33's public holdout panel (`DF33/code/fetch_holdout.py`: h-npm, h-json, h-bin, h-ver, h-src, h-mix,
h-rnd), refetched for DF36 and checked against registry digests. It was fetched during DF36 screening but not read
or measured before this commit. DF36 screened only on the F15 dev families (ts-js, esb-elf, npmA, jsonA).

**Lanes:** hot (reclaimed CDC), opt (`authority optimize -apply`, defaults), cold (LZRC cold tier), remote (cold,
offloaded to a local S3 endpoint behind the DF22 shaper, 20 ms, 200 Mbit/s). One host, 4 vCPU, ambient
credentials removed from every benchmark process.

**Measurements:** (a) engine-only `TestDF36RangeProfile`: warm 4 KiB, 64 KiB and whole reads of current objects,
incumbent and candidate alternated, 3 repetitions, medians; (b) `TestDF36Panel` signed GET/HEAD/range, history and
mixed 4/16-client traffic, incumbent then candidate, every read SHA-256 checked and `verify -deep` per lane.

**Rules**
- R1 exactness (hard): every read exact, every lane passes `verify -deep`, no harness failure.
- R2 authority gain: on each family whose opt lane serves its current objects from authority records (incumbent
  4 KiB allocation > 100 KB/read), candidate 4 KiB CPU/read <= 0.70x and allocation <= 0.50x the incumbent
  (medians). No such family on the holdout makes R2 NOT EVALUABLE, not a pass.
- R3 no engine regression: every (family, lane, size) median CPU/read <= 1.15x (dev noise reached +-15% between
  repetitions); the sum of medians over all cells <= 1.05x.
- R4 signed service: per workload, summed cpu_us_op over families and lanes <= 1.05x; remote GETs and bytes
  within +-5%.
Post-holdout investigation, if any, is labeled as such in LEDGER.md.
