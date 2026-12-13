# MA2722: In-process remote-tier verification holdout

The exact MA2717 sealed engine
`93d57e925c1334131fa4edbb52558437a5573709` passed five missing/damaged
remote and cache integrity controls, plus the disk-seeding and
warm-memory cases under race. The fixtures use local in-process
S3 endpoints, not a production network or paid account.

- A warm disk or warm memory cache did not hide damaged pack bytes.
- When only remote record payloads changed, every deliberately
  damaged chunk remained detectable. The cold control also passed.
- The disk-seeding fixture recorded 18 GETs and 6,875,776 bytes for
  six packs holding 6,750,426 file bytes, plus 426 disk-cache hits.
  These are test-fixture safety limits and counters, not deployment
  I/O or a claim of speed.

No engine changes in this checkpoint. It does not override MA2718's
local serial performance gate.
