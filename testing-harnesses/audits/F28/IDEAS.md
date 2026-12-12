# F28 ideas (future work only; nothing here was run)

- Native `zeros3 calibrate`: port `TestF28Calibrate` into a subcommand writing `calib/<host-id>-<rev>.json` beside, not
  inside, store metadata; refuse when free space < 5% + 256 MiB; quick (~4 s) and full (~17 s) budgets.
- `zeros3 plan -profile storage|balanced|latency`: the `code/f28plan` rules over calibration plus workload facts from
  `stats`/rawSampler; output a plan document with incumbent values so `apply` and `rollback` are symmetric.
- Expose `maintenance-raw-min-benefit` (online) alongside offline `repack -raw-min-benefit`, plus `off`, so a
  latency-profile server can keep packs raw without disabling maintenance.
- Sustained-capacity probe: scaling bursts fit inside one CFS period and overstate capacity under a quota; run each
  width for >= 3 periods or read `cpu.stat` throttling during the probe.
- Tail-aware admission: per-pack read heat (range GET counts) so hot raw packs stay raw while cold ones compress,
  instead of one store-wide threshold.
- Re-fit `rgModel` from calibration (fixed/slope per codec) and version it as producer identity, so plan-cache keys
  change when the host changes rather than when the binary changes.
- Single process memory budget: one `-cache-mib` split by observed hit value (chunk vs manifest vs NS page) with a
  ghost-cache estimate, replacing six independent defaults.
- Throttle-aware maintenance pacing: adapt workers per pass from `cpu.stat` nr_throttled and foreground p99 rather
  than a fixed count chosen at start.
- Calibration drift check: compare a 1 s mini-calibration on start with the stored one; replan when slopes move > 15%.
- Price-sheet input (CPU-hour, GiB-month, request, egress) as a file so storage-vs-CPU trades follow real billing.
