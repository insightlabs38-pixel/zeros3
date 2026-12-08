# LR323: a two-component cold-read trade, not a clear winner

Four LR322 cohorts; both 4/8 KiB global cores, each with per-cluster suffixes and at most 16 KiB total decoded state on a read. 2,600 exact native root checks over two identical byte repeats. Each native record selects best independent/core/tail/concatenated encoding; charged shared bytes and root routing included. Control is the single-component 16 KiB global or cluster16 lane on exactly the same roots. Encoded component bytes plus assumed routing and framing were counted in the estimate; no physical store or device timing claim.

| Broad cohort | Global 16 KiB bytes / worst cold file | 4 KiB core + local | 8 KiB core + local |
|---|---:|---:|---:|
| curl (240) | 394,210 / 26,266 B | 410,415 / 22,908 B | 406,897 / 24,145 B |
| nginx (240) | 471,067 / 12,666 B | 484,896 / 11,127 B | 477,666 / 11,967 B |

The two-level points reduce worst modeled cold bytes 5.5–12.8% vs global 16 KiB at 1.4–4.1% more stored bytes. They can require reading two independent component objects, so bytes alone don't establish a latency win. On changed-only curl and jq, the two-level lanes cost more total bytes, more survivor bytes and higher worst cold bytes than single local 16 KiB components, despite sometimes pinning less shared-state overhead. These changed-version cases still do not price the native delta planner and are not a standalone engine claim.

**Hold.** Smaller dictionaries have value, but this added route is not a convincing default. Prioritize actual ownership/prune and comparable native optimized-root layouts over tuning the 4/8 KiB partition against these same cohorts.
