# Reproduce MA255

Lab patch applies to MA251 `645dc0e172ad7036c4a85787b947d13dba2b086e8cf7dd43e01129bb42375114`. Copy ma255_envelope_test.go without .txt and run `go test -v -count=1 -run '^TestMA255PlanCacheEnvelopes$' zeros3.go ma255_envelope_test.go`.
  
Exact alternative is intentionally unselected and applies to MA252 `07a02e3744092941709c82ac6d7e7488b8a4aec4b9969c5e0e817d497f1bcb0e`. Copy ma255_exact_test.go into closed DF46 root tests and testdata, apply frame-writer-only.patch, run `go test -v -count=1 -run '^(TestMA255SelectedPlanCache|TestDF45ProducerIdentity|TestDF24.*|TestDF28.*Plan.*)$'`. Expect only TestDF45ProducerIdentity to fail under this preview's old constants. Raw exact timings use the corrected labels in labeled-native.log. Go 1.27, two pinned CPUs, GOMAXPROCS=2, GOGC=73, ext4 TMPDIR. Verify split evidence archive hashes.
