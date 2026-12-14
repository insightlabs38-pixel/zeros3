# MA2877 — Price startup worker latency against concurrent signed reads

The natural million-row workload gained wall time with compact
two-reader identity overlap at GOMAXPROCS 2. Run a second preopened
read-only store against the same immutable packs while the tested
store reopens, with fixed signed peer request counts and AB/BA pairs.
Compare reopen wall and peer request p95, not just global process CPU.
Keep fresh-only, non-cold compact overlap as diagnostic and do not
change worker defaults. One Go process models contended CPU, not
a cross-host or cold-device deployment.
