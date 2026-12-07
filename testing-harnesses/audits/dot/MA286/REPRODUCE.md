Final base: closed DF46 through MA285, zeros3.go SHA-256 5d563d8f795e3b9dc015b923088931732bc87c6f55ef6f2117a4b341abb49e9d. Apply patches/selected.patch to obtain SHA-256 9d2f95c297e444f87f59cb5f3b7cc614bdf96370ff9bea401d21ea37b1e430db. Copy the two Go test files beside it. code/ma286_stock_test.go is native sparse and capture code as frozen before the patch, renamed. Go 1.27, GOMAXPROCS=2, affinity 0,1, GOGC=73, GOFLAGS='-p=1 -buildvcs=false', local ext4 scratch.

    go test -v -count=1 -run '^TestMA286CaptureScratch$' zeros3.go ma286_capture_test.go ma286_stock_test.go

Measurements were taken on the identical sparse/capture hunks over the intermediate parser from MA285 (4a53b07dbb7cf3bd06329786efcc50fad215c57278dcd02da48a01b25c2d5275), because capture does not parse the inventory it creates. The final chain was rebased without conflicts and retested. The 3 sizes x 3 geometries run paired native capture through inventory, file and directory fsync. Every arm checks equal complete inventory and capture counts. The reference and selected first passes separately compare every copied file SHA and ext4 allocation. No network timing.

On the full overlay with MA285 and native DF38/DF40 backup tests:

    go test -short -v -count=1 -run '^Test(MA286CaptureScratch|MA285InventoryGrammar|DF38ManagedBackup|DF40ManagedBackup)' .
    go test -race -short -v -count=1 -run '^Test(MA286CaptureScratch|MA285InventoryGrammar|DF38ManagedBackup|DF40ManagedBackup)' .
    go vet zeros3.go
    go build zeros3.go
