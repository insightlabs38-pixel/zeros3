# DF143: verified append restart warming and prediction cost
**Disposition:** held demand policy, no default change. Owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine blob 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a.

Actual 12 independent native streams, authentic CLDR/CRD and gzip byte ranges of 1–8 MiB. Append to three preceding hot streams using native operations; clean close and independently restore the same exact store for four reference policies in three future traces. Cold native baseline, three previously active streams, three largest streams, and intentionally clairvoyant first three future streams as an upper bound. Rebuild state through the existing exact served-reader and whole-object SHA-256 comparison; marshal that verified hash state only into existing in-memory cache under the exact manifest SHA. No persistent state, no skipped verification, no change in append semantics. The heat input is a known previous test trace, not a claim that the native manifest encodes append-specific heat.

| trace | prior-3 first-three hits | warm bytes | unused bytes | cold rereads → prior |
|---|---:|---:|---:|---:|
| Stationary | 3 | 13631559 | 0 | 6→3 |
| Shifted | 0 | 13631559 | 13631559 | 6→6 |
| Mixed | 1 | 13631559 | 2097176 | 6→4 |

Stationary first three appends drop from 14.47/20.95/32.87 ms to 0.240/0.311/0.164 ms **after** 67.53 ms of explicit prewarm; whole measured work 161→148 ms including warming. Shift wastes 59 ms upfront and total 107→167 ms; mixed 131→129 ms. Largest-first warms 23.07 MB and wastes 7.34–15.73 MB, with total worse than stock on all three cases. The diagnostic clairvoyant lane hits the first three but still incurs prewarm; one stationary lane has a major unrelated timing outlier. Timing is a single fresh-store-copy panel and descriptive, not a p95 or startup SLA. Structural exact counts and wasted byte cost matter more than the noisy total wall.

All 12 mode/trace combinations reproduce native stock chunk reference geometry and object SHA and read the full new bodies after close/reopen; deep verification passes. Preserve the source and evidence, but payment of preload work is not the same as eliminating it. Future measured policy should use bounded prospective prior-heat admission, foreground cancellation, total I/O and resource bounds, and cross-lifetime current identity checks, while retaining ordinary verified cold path. No persistent hash checkpoint or weaker proof.

Reproduce exact owner with this Go test, Go1.27, GOMAXPROCS=2. ZEROS3_BACKLOG_221_ROOT points to the prior ingress/ext4 fixture tree; source SHA-256 values in panel. `go test zeros3.go zeros3_backlog_append221_test.go -run '^TestBacklogAppend221RestartDemand$' -v`. Build and panel passed.
