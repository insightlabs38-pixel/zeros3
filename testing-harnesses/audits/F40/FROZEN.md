# F40 frozen spec (written before any held-out data was fetched or run)

Engine pin: research/next b82b981af. Candidate: patches/f40-lifetime-classes.patch (MaintOptions.Lifetime).
Lab: code/zeros3_f40lab_test.go.txt (+ zeros3_f40native_test.go.txt for the native arm), built by code/build.sh.
Dev families used to choose every threshold below: d-express, d-nyt, d-zipf (code/families.sh).

## Held-out families (fetched only after this file is committed)

- h-requests: `fetch40.py data/h-requests https://github.com/psf/requests` (all paths, first-parent order, commit times), K=3, weekly ticks.
- h-flask: `fetch40.py data/h-flask https://github.com/pallets/flask`, K=3, weekly ticks.
- h-co2 (overwrite dataset): `fetch40.py data/h-co2 https://github.com/owid/co2-data owid-co2-data.csv --partial 1 --max-versions 150`, K=3, daily ticks.
  Fallback, decided now: if that fetch exceeds 30 min or 3 GB, add `--every 2` and keep 150 versions.
- h-zipf (controlled skew/retention shift): `synth:zipf:4000:30000:7331:0.8:15`, K=2, snapshot at day 40,
  delete burst (every 4th key) at day 90, snapshot dropped at day 150 (script in families.sh).
Tick counts follow `loops()` in families.sh (span / tick + 2). Arrival order and commit timestamps are preserved.

## Arms (each one lab run per family; F40_CLASS)

arrival (incumbent, MaxLivePercent 50), arrival-m60/m75/m90 (MaxLivePercent frontier), oracle (hindsight deaths
from the arrival run, no guard), retain-b6g1024 (lab model of the candidate), native-b6g1024 (THE candidate:
edges 24,168,720,4320,17520 h, guard 1 MiB), native-b6g256, age-b6g1024 (generational, SepBIT/LFS-style),
curhist-g1024 (DF101 signal).

## Scoring (code/score40.py, unchanged after this commit)

bh = allocated byte-hours; dead = sum(stored x (freed_h or end - death_h)); dev_w = device write bytes;
maint_w = maintenance write bytes; pass_cpu = summed pass CPU; amp, runs_bw, cold_p50 = cold-read locality.
Frontier: arrival m50/m60/m75/m90 points, linear interpolation of bh in dev_w (beyond the ends: nearest point).

## Hypotheses and pass rules

- H1 software: on h-requests and h-flask, native-b6g1024 bh <= 0.95 x arrival and dev_w <= 1.05 x arrival.
- H2 Pareto: on each held-out family, native-b6g1024 bh < frontier bh at its own dev_w. Prediction: holds on
  software, fails on h-zipf (dev: dominated on d-zipf), unknown on h-co2.
- H3 oracle gap: on software held-out, native closes >= 50% of arrival -> oracle dead byte-hours.
- H4 locality: native amp and runs_bw <= 1.10 x arrival, cold p50 <= 1.25 x arrival, on every family.
- H5 cost: native pass_cpu <= 1.5 x arrival in the lab runs; interleaved same-host A/B with an A/A control
  for per-pass CPU on h-requests (arrival vs native, 3 rounds each order).
- H6 negative control: age-b6g1024 and curhist-g1024 each leave more bh than native at equal or higher dev_w
  on software held-out.
- H7 backlog: online convergence of an unmaintained history writes within +-10% of one offline repack and ends
  within +-2% allocated bytes (c-requests-on/off).

Adoption rule: recommend MaintOptions.Lifetime as an opt-in for keep-last version-history workloads only if H1,
H2 (software) and H5 pass; never as the default if H2 fails on any held-out family.
Anything run or changed after this commit is labeled post-freeze in the README.
