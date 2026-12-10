# F27 follow-up: does maintenance reclaim the txn footprint excess? (pre-registered)

Written and pushed 2026-12-10 16:13Z (commit c427342a; its first version said 16:16Z by mistake), before the first run. Engine 097a411a, same binary as raw/ab (bin/z3).
Arms: split (default) and txn (ZEROS3_PUBLICATION=txn). Cohorts: c1 and v4 exactly as in code/ab/ab.sh. 2 reps,
order split-txn then txn-split. Per run: put with iobench as in ab.sh, then measure `du -sb` (D0), run
`zeros3 gc -apply` (D1), then `zeros3 repack -apply` with default flags (D2), all with the arm's environment.

Rule M1: the excess is "reclaimed by default maintenance" if the median txn/split D2 ratio is <= 1.005 on c1 and
<= 1.010 on v4. Otherwise report the remaining excess in bytes per object. No other rule; no re-runs except a run
that errors, which is reported.
