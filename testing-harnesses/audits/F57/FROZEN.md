# F57 frozen plan (written before any held-out input was fetched)

Pin research/next d1a28c22c (engine ca04c184). Candidate = pin + patches/0001 + 0002 (engine blob ea55ae26, local commit 76fb4dbe).
Dev inputs used so far: libuv (40 tags v1.27.0-v1.53.0) and redis (30 tags 8.2.9-8.12.2), each kept whole and kept 5.

## Held-out inputs (not read by the lab or by me before this file is pushed)
- zstd: https://github.com/facebook/zstd.git, the last 30 tags matching `v1\.[0-9]+\.[0-9]+`, keep all and keep 5.
- tmux: https://github.com/tmux/tmux.git, the last 25 tags matching `[0-9]\.[0-9]+[a-z]?`, keep all.
- syn (SYNTHETIC, labelled): code/gen_syn.py 24 releases, keep 2 (no dedup, no compression, most content dies young).
All with code/fetch_tars.sh (real tag dates, gaps capped at 60 days), 6 domains, k 4, m 2, quiet 365 days.

## Arms
- L-pin: the lifecycle on the pin, six plain domains. L-cand: the lifecycle on the candidate with domains 4 and 5 cold (LAB_COLD=2).
- Recovery (code/recover.py, strace-counted bytes per domain, every result compared with the oracle): pin on L-pin's store,
  cand on L-cand's store, cand0 (candidate build, no class) on L-pin's store. Scenarios restore-all, restore-lose-0..3,
  restore-lose-0,1, repair-all, repair-lose-0, repair-lose-2. Two passes per arm, interleaved pin / cand / cand0.
- Model (code/econ.py, prices.json versioned 2026-12-24; a MODEL over measured lifetimes): W6, H-pin, H-cold, H2, G30/90/180.

## Hypotheses and bars (fixed now)
1. Exact: every held-out restore and repair in every arm returns rc 0 and an oracle-equal store with a clean deep verify.
2. All warm present: the candidate reads at most 0.1 MB from cold domains in restore-all and repair-all; the pin at least 10x that.
3. One warm domain lost: the candidate's cold bytes summed over restore-lose-0..3 are at most 0.7 of the pin's, and over
   repair-lose-0,2 likewise (dev: 0.40-0.55 and 0.52-0.60).
4. Two warm lost (restore-lose-0,1): the candidate reads no more cold bytes than the pin.
5. No class: cand0's own helper_bytes_read equals the pin's in every scenario (per-domain strace bytes vary run to run in the
   pin itself, raw/dev/rec-dev-pin-aa.jsonl, so they are not the bar).
6. Generations (0002): over L-cand no generation root or metadata file stays in a cold domain after a pass; cold files written
   are at most 0.6 of L-pin's; metadata allocated at the end at most 1.35x L-pin's.
7. Model: H-cold below H-pin on storage+checks in every history x price row; H-pin above W6 in at least two thirds of rows.
8. Time: the candidate's median restore and repair wall per scenario within 1.25x the pin's; L-cand maintenance CPU within 15% of L-pin's.
Decision rule for the settle gate (G, not built): build it only if G90 beats H2 on storage+checks by at least 10% in at least half of
the held-out rows. A miss of any bar is reported as a miss; no bar is moved after the held-out data are read.
