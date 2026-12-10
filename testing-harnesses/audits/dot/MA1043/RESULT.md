# MA1043: window trailer sizing and frame lookup

Integrated DF65/66 097a411. Hold the three-way stack. Advance bounded read/write sizing independently (MA1046); keep stride only as a candidate if full signed attribution shows a need.

- Compared exact written metadata bytes, parsed frame fields/locations and direct offset selection across regular and irregular tables (0–32,768 rows). Validated 432 signed 4 KiB native migration/reopen responses across two deterministic source histories.
- Opening 4,096 frames dropped 1.18 MB/51 allocation events→0.46 MB/6. At 32,768 frames, 13.37→3.61 MB. Sizing is based on the checked byte count of the entire table and exact minimum row length, not a speculative count.
- Writing 4,096 frame records allocated 687→164 KB, 24→2 events; at 32,768 frames 6.64→1.25 MB. CPU timings varied, especially with combined stride at the largest scale.
- Direct stride lookup saved about 6–8 ns in wide regular tables, but adds persistent state, has no benefit on irregular tables, and did not earn a user-visible serving change. Exact frame body/authentication is untouched.
- Initial generator fixture had an incorrect test-only seed type and did not execute. The one-line fix compiled and all bounds/control receipts passed.
