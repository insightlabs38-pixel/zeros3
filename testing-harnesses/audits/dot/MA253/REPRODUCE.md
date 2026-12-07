# Reproduce MA253

Use exact selected MA251 source `645dc0e172ad7036c4a85787b947d13dba2b086e8cf7dd43e01129bb42375114`, DF46 root tests/testdata, and copy ma253_pin_test.go without .txt. Standard Go 1.27, two CPUs, GOGC=73, GOMAXPROCS=2, ext4 TMPDIR and loopback/native private test stores only.
```sh
go test -v -count=1 -run '^TestMA253(PinnedCatalogEpoch|TransientMembershipMiss)$'
```
The second test passes by proving the candidate *accepts* a mixed view. There is no engine patch. Verify raw archive SHA-256.
