# DF33 frozen confirmation rule (written before any holdout byte was fetched)

Engine under test: `zeros3.go` sha256 `b3970da801cc9c36b180c42f6a9253567041019dc00f1feb2a585950973f95f6` (checkpoint
`c59a14dd` plus test files only). Incumbent: `195bb29` (DF32 close). Harness: `zeros3_df33_panel_test.go` with
`DF33_REMOTE=1`, two alternating reps per lane, medians per family; lane order incumbent, DF33, incumbent, DF33.
Inputs: `code/fetch_holdout.py` (sha256 `81172e16...25cbc`), families h-npm, h-json, h-bin, h-ver, h-src, h-mix,
h-rnd; none used by F15, F17 or DF33 dev. If a family cannot be fetched it is reported NOT RUN, never replaced.

Primary metric: cold pack bytes after the production cold rebalance. Bounds come from the dev run
(`raw/dev-final-compare.txt`: per-family timing noise up to +-20% on the controls rnd/tgz, byte results exact).

| rule | requirement |
|---|---|
| R1 exactness | every current and retained version reads back with its SHA-256 locally and after offload; `verify -deep` clean (mandatory) |
| R2 bytes | aggregate cold pack bytes at most 0.99x incumbent; no family above incumbent + max(0.2%, 8 KiB) |
| R3 allocation | aggregate store allocation (plan cache excluded) at most incumbent; no family above + max(0.5%, 16 KiB) |
| R4 remote | aggregate local + remote allocation after offload at most incumbent; isolated 4 KiB remote GET bytes and GET count each at most 1.05x aggregate |
| R5 maintenance | aggregate rebalance CPU at most 1.5x and wall at most 1.6x incumbent (dev: 1.23x, 1.27x) |
| R6 reads | aggregate local whole-read CPU at most 1.10x; aggregate local 4 KiB range latency at most 1.15x; peak RSS at most 512 MiB in every lane |

Verdict use: all of R1-R6 pass -> the mechanism is confirmed for default use. R1 failure blocks the batch. Any other
failure is reported as such; tuning after the holdout needs a fresh confirmation set, labelled post-holdout.
Expectation (not a gate): aggregate cold bytes -2% to -8%.
