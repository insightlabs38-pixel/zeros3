# Reproduce MA249

Use the closed DF46 root tests and testdata with Go 1.27, GOMAXPROCS=2, GOGC=73, two pinned CPUs and ext4 TMPDIR. All HTTP is signed loopback. Rename .go.txt tests.
  
For stock-versus-guard comparison apply observe-lab.patch to MA247 SHA-256 `9ca51b414b4a170fda8bd094c8b7bfaca9c7b7af03557b3cac14fc4bc3fccd00` and run `go test -v -count=1 -run '^TestMA249InspectVersionTransitions$'`.
  
The selected patch applies instead to MA248 SHA-256 `a96d0c3d7cd3ca0cfcb73a7132ce8d6c5468cc8346ee2ed7be2fb2d75929d02e`. Copy exact tests and the MA247 signed inspection test. Normal and focused race selectors can be read from evidence filenames/test names; the exact MA249 prefix runs both the ordinary overwrite and blank-version compatibility checks. Standalone build and file vet were separate. Verify raw archive part checksums.
