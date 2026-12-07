# F23: remote I/O, network execution and data movement

Source pin 3ab035dd (DF48 close). Every remote path of the engine (offload, recall, restore, verify -deep,
tier move, scrub, managed backup, foreground GETs, replication, delta history reads) driven through real
`zeros3 serve` endpoints behind a shaping, recording proxy, with an independent signed client checking
every byte. Close: COMPLETE. No CRITICAL or HIGH findings.

Read in this order:
- FINDINGS.tsv: 16 rows. MEDIUM: F23-001 serial 32 KiB GETs in uncached scans (recall/restore 101 s for
  37 MB at 80 ms), F23-002 verify -deep, F23-013 serve ignores ?versionId (DELETE naming an old version
  deletes the current object), F23-014 delta representations cost one round trip per dependent record.
- DECISIONS.md: what to integrate (P1, P2 with P4), deepen (P3, pricing), hold, reject; gap to production
  and the qualification lanes that were NOT RUN.
- CRITICAL_PATH.md: serial depth per path, calibrated floors (MODEL), the dependency lane.
- NETWORK_MAP.tsv (one row per lane: requests by verb, bytes, connections, in-flight, latency),
  TRANSFER_ECONOMICS.tsv (bytes and requests per logical byte, depth, a MODEL grid over RTT x bandwidth).
- HANDOFF.tsv: 15 rows; F24 gets H13 (versionId), H01 (P3 crash states), H02-H08, H15 (multipart orphans).
- IDEAS.md: F23-I001..I014 with status. HOLDOUT.md: rules frozen at 395250ea before the holdout existed.
- patches/MANIFEST.md: P1 scan windows, P2 deep lookahead, P3 pipelined offload (off by default),
  P4 source map, tests; hashes, apply checks, test results.
- METHOD.md, REPRODUCE.md, RECONCILIATION.md, STATE.md.

Headline numbers (holdout, 80 ms RTT, 100/100 Mbit, median of 3, all exact):
- recall 101.0 -> 6.43 s (15.7x), restore 101.8 -> 7.48 s (13.6x): requests 1,144 -> 7.
- verify -deep 31.5 -> 9.27 s (3.40x), identical verdicts; tier move 1.30x, scrub 1.40x.
- offload 1.16x with P3 (opt-in); backup, foreground and replication already near their floors.
- Delta history reads (one repetition): 0.37 s chunked vs 4.85 s (default optimize) and 9.22 s (archive).

Facility and evidence (code/, raw/):
- code/netproxy shapes and records every remote request (no headers stored); code/loadgen is an
  independent SigV4 client; conf.sh, dl.sh, calib.sh, faults2.sh, vid.sh run the lanes; conf_eval.py,
  mkmap.py, econ.py, rounds.py build the tables. raw/ holds receipts and gzipped request traces.
- Loopback scratch credentials only; no cloud, no paid service, no real buckets, no TLS.
- Toolchain: engine binaries built with Go 1.27.0 (auto-downloaded; host Go 1.24.7), CGO on, GOAMD64=v1.

Not done: real providers, TLS, WAN loss and slow start, power loss; root-qualify, authority,
authority-race, fuzz and multi-lane qualification; any build or test on research/next 5212a605.
