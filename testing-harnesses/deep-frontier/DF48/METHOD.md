# DF48 method

- Phase A lab (`code/zeros3_df48lab_test.go`, build tag `df48lab`, copied into the root to build): one store per
  population, objects of fixed size (1 KiB: packed segments; 8 KiB), passes via `maintainOnline` after 0 / 0.1 /
  1 / 10% overwrites, process CPU (getrusage user+sys), allocation (MemStats.TotalAlloc), CPU and allocation
  profiles of the no-op pass (`ZEROS3_DF48_PROF`). Incumbent lab binaries are built from a worktree of 7c4bd244
  with tag `df48base` (no memo); `ZEROS3_DF48_REUSE=1` marks candidate lab passes as scheduled.
- Screening A/B (ab1, 200k x 1 KiB): base / candidate fresh / candidate reuse, one run each; ab2 was stopped
  after its first arm to keep the timing lane free for h48 (its partial file is kept).
- Confirmation h48 (FROZEN.md, frozen at 1b6a71c before any run): the real runner's scheduled pass and kick pass
  over a 12-epoch chronological trace, three fresh synthetic families, three reps with alternating arm order,
  identical inputs per seed in both arms, a full-scan oracle after every pass, reads by SHA-256, reopen and verify
  -deep at the end. Rules evaluated by `code/h48_rules.py` unchanged.
- Correctness tests (`zeros3_df48_test.go`): memo mark vs fresh mark vs full scan at every rotation slice of a
  mutation sequence; damage detection within one rotation and memo drop; prune forget; budget and disable; gate
  wakes for policy edit and due staging file; fuzz of the lean binary decoder against the original.
- Noise: dev passes vary +-15-25% run to run at 200k (ab1 base vs ab2 base); h48 uses sums over 12 epochs and
  medians of 3 reps; R3 thresholds were set below the screening effect (~0.65-0.75) and above the noise.
