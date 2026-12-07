# Reproduce MA247

Lab patch starts on selected MA244 source `6228af222c37b22b30d73f20a76037020af687aec30802a681f93c9e947aad18`. Copy ma247_inspect_test.go into the full closed DF46 test tree and run `go test -v -count=1 -run '^TestMA247Inspect(Matrix|Signed)$'`. Native loopback server only.
  
The selected patch applies to MA246 `9b90ef14c38658f0992cae9d7f27bb62cdd7c2a3a31b5f0aafac0c3c5b6bfb11`. Use inherited root tests/testdata with ma247_exact_test.go. Normal and focused race test selectors are in their raw logs; standalone build and file vet passed. Go 1.27, GOGC=73, GOMAXPROCS=2, two pinned CPUs and ext4 TMPDIR. Verify raw archive part hashes.
