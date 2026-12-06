# Reproduction

Base source SHA-256 b9fa854701fcbcefe23d3c898893d3535f5d684a39e1efa31f8955f1931f874c (MA150).
Selected source SHA-256 945e12c9aa2ed32f4769860812965e202c887b49ac232d7c06fdc9a939baec8f.
Use scratch packages, and create each variant with harness/reuse151.py
or the matching screen patch. Do not apply LR90's read-side candidate.
Reuse MA149's existing private cache fixture adaptations when restoring
root tests. Load recall151_test.go into all four cases and add
lzrc151_test.go for the live loopback fixture. Add workspace151_test.go
to verify/all cases only (the extra private verification gate).
Go 1.27.0 linux/amd64, GOMAXPROCS=2, GOGC=73, pinned CPUs.
Run TestMA151MatchedWorkspace for the paired isolated staged-file checks;
alternate order each repeat and use exactly the same staged input file.
Run TestMA151NativeFileCosts on base, verify, copy and all in rotated
process order. TestMA151NativeRecall and TestMA151RecallRefusal compare
exact native bytes, registration, and unchanged stub/sidecar on failure.
TestMA151NativeRecallLZRC is the codec/dictionary holdout.
The loopback uses remote packs and real staged-file verification, not
a production network measurement. Heap counters are cumulative allocated
bytes, not peak or RSS. Preserve matching cohort files for stats151.py.
