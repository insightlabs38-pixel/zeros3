# MA499: native Zstd page geometry supports small independent buffers
Five pinned byte-exact whole Parquet objects directly encoded/replayed by ZeroS3. The 561-column DuckDB file is included in the direct codec proof, not claimed admitted by the ordinary synchronous producer.

| Object | Zstd frames | Model frames, extent = window | Largest unit bytes |
|---|---:|---:|---:|
| HAR DuckDB 16 | 32 | 12 | 1,804 |
| HAR DuckDB 128 | 256 | 73 | 1,804 |
| HAR DuckDB 561 | 1,122 | 505 | 2,520 |
| PyArrow v1 fixture | 45 | 9 | 3,834 |
| DuckDB control fixture | 18 | 13 | 6,127 |

All 1,473 sampled frames use one block; all 612 model frames fit a validated extent ≤128 KiB equal to the formal window. The largest model extent is 37,318 bytes. A bounded sequential previous-position ring and exact history are worth testing beyond MA479 seek. No admission or codec limit change.

The [128 body profile](raw/128-zstd-buffer-callers.txt) isolates ~159 MiB of replay-unit buffering and ~1,024 MiB of producer parser buffering. The latter is setup, not the timed read. Separate follow-ons: [MA500](../MA500/PLAN.md) replay buffer, [MA502](../MA502/PLAN.md) replay model/history, [MA503](../MA503/PLAN.md) producer input.
