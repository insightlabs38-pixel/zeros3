Base raw zeros3.go SHA-256 45f1fc204c400b7c0aa796a0c8261c1aba7968424dc144f8b790c9e9986ea612
(MA304 on closed DF47). Apply selected.patch for 034819f2c410dbee7e485faf9e515eff47ca91b65ef6fd6ffe0170563cad1a73.
Proof target candidate copy code/ma306_wire_test.go only.

    go test -short -v -count=1 -run '^Test(MA306ProjectedWireExact|ListObjectsV2_)' .
    go test -race -short -v -count=1 -run '^TestMA306ProjectedWireExact$|^TestListObjectsV2_' .
    go vet zeros3.go
    go build zeros3.go

For measurement use paired-harness.patch rather than selected.patch, and
copy only code/ma306_endpoint_test.go. First ablation uses initial-harness.patch.

    go test -short -v -count=1 -run '^TestMA306' .

Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOGC=73, GOMAXPROCS=2, CPUs 5,6; ext4.
Seven rounds of 11 requests warm and 4 purged, per arm; candidate=1; controls=0,2.
