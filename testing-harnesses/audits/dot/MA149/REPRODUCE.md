# Reproduction

Base is the MA148-selected cumulative source (SHA-256
9744ba6631059827b48fe4dc5076bd65fe01780f5e7a2ffa0ecd6de63e98736b).
Apply patches/selected.patch to that exact zeros3.go in a scratch Go package.
Its resulting source is a9fccd8339de8f450b4db9b3030016fb419d2888a604ceb97e1c0d64adb9dc15.
Apply the separate private fixture reset patch to base test files only when
testing the linked workspace. Restore MA147 native proof fixtures and use
harness/grid149.sh with three binaries built from base/tail/list.
Use harness/fixture149.py for corresponding old-private-test resets. The
native fixture constructs actual packed DEFLATE sidecar bytes using
buildRemoteReadIndex and authenticates all installs before timing;
concurrent149_test.go separately tests winner identity and retained geometry
after eviction. The timed read does not touch a network endpoint.
Run stats149.py against raw/, and run TestMA149ResidentCost with
memory149_test.go plus lru149_test.go for isolated GC live heap comparison.
Go 1.27.0 linux/amd64, GOMAXPROCS=2, pinned worker mask, rotating variant
order; construction/GC outside timed sections. Comparisons share generated
bytes and seed, and the per-cell statistic uses matching cohort/repeat keys.
