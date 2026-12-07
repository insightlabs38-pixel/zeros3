# Reproduce MA281

Apply the selected patch with zero fuzz after MA276 SHA-256 `7a814bf38b7d166fe128b638699cce9319b21a8a073cc3a70df36ec8e1b564e0`; exact result SHA-256 `83305bb7cc42ff0e1e3d17320d6071176224082ac4e7dd3e8ad949632fa3621b`. Go 1.27, GOMAXPROCS=2, GOGC=73, ext4 TMPDIR and pinned pair. Affected full-root normal/race tests and standalone checks are in the raw files.

For the baseline pure lookup lab, copy locator_variant.go.txt without .txt as the pointer adapter, plus ma281_locator_test.go. On exact selected code the adapter is already in native source; do not copy a duplicate. `go test -v -count=1 -run '^TestMA281SegmentBatchLookupGeometry$' zeros3.go locator_variant.go ma281_locator_test.go` reproduces baseline geometry; raw modes 0/3 stock value gather, 1 pointer gather, 2 coalesced map.

For full native known-group wall compare unpatched and selected source using the same ma281_native_test.go. Compile with `go test -c -o arm.test zeros3.go ma281_native_test.go`. Set MA281_N and MA281_REPEAT=0 or 1. Run TestMA281ActualDuplicateSegmentBatch six times per shape in rotating base/candidate/aa order; aa is baseline binary. Include warm known controls and verify exact unchanged submitted records/body bytes. This measures allocation and elapsed work, not write throughput.
