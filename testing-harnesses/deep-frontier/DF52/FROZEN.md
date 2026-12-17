# DF52 frozen confirmation h52 (written before any h52 input was generated or run)

## Identities
- Incumbent (base): research/next e4958a4f (DF51 close), zeros3.go sha256 e240c249.
- Candidate (cand): zeros3.go sha256 b79f37c772b80d98 (checkpoint c6df1b32) = pack format 2 (16-byte record
  headers: 8-byte digest anchor, u24 logical, u24 stored, codec, zero), store feature packhdr2 recorded at
  store creation, `repack -pack-format 2` migration, writer-accurate repack/rebalance estimates.
- Harness: `code/zeros3_f16_cost_test.go.txt` sha256 dffc5bed (DF47 copy + a format 2 record scanner; base and cand
  run the identical file), DF44 `zeros3_df35_preset_test.go.txt` 4f638692, `code/ab52.sh` deda26e0,
  `code/rules52.py` a3242de0. Go 1.27.0, same host (4 vCPU, 15 GiB), each arm built with -tags f16cost.
- Inputs: `code/mkhold52.py` sha256 8513312c -> `manifest-h52.tsv`. Authentic sources no DF cohort used
  (/usr/include, /usr/share/zoneinfo, /usr/share/mime, GOROOT/src/go, the 4 largest /usr/bin files not in H51)
  plus labeled synthetic H52-json (20000 small JSON, seed 5252) and H52-rnd (5000 x 1 KiB random, seed 5252).
  Development inputs were D52-enc (GOROOT/src/encoding), D52-doc (/usr/share/doc), synth:10000:1024:44.

## Lane
F16 cost lane per family: PUT every object (fresh store), exact reads; maintenance (gc, repack -compress,
compact, gc); exact reads + verify -deep; cold rebalance; exact reads + verify -deep. F16_VERIFY=1 F16_MAINT=1
F16_COLD=1. 3 reps, base/cand alternating, order flipped each rep (`ab52.sh`). Metrics: allocated bytes
(st_blocks) of the whole store after put / maintenance / cold; record headers + index bytes; process CPU
(user+sys) of PUT, maintenance and cold; GET p50; cold open time. Medians per family.

## Rules (decision metrics; `rules52.py`)
- R1 exactness: 3 runs per arm and family, every run verify -deep after put, maintenance and cold, exact reads.
- R2 mechanism: per family, realized after-maintenance saving >= 0.8 x (28 B x base record count) - 8 KiB.
- R3 bytes: aggregate of the four authentic small-object families (inc, tz, mime, go) after maintenance
  <= 0.990 of base; every family <= 1.000 after maintenance and after cold.
- R4 CPU: geomean over families of cand/base medians <= 1.05 for maintenance, cold and PUT CPU.
- R5 reads: GET p50 geomean after maintenance and after cold <= 1.05.
- R6 controls: H52-bin after maintenance and after cold <= 1.002; H52-rnd after maintenance <= 1.000.
- R7 cold open time geomean <= 1.10.
Noise basis (dev d1, one rep under concurrent load): CPU ratios 0.92-1.08, GET p50 0.78-1.11, bytes exact
to the record. No rule changes after any h52 run; a revised candidate needs a new holdout.
