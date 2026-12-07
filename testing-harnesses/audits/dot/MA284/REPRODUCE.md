Base: closed DF46 with selected overlays through MA283; zeros3.go SHA-256 56673736bd0ed4baf64d405095270cf62a965b1cc4e71f3f605e57e67609182a. Apply patches/selected.patch; selected SHA-256 dbb6e078e8333886f0d3aeb6f11def87433e40679c9e8d62624b79300840b5e4. The selected changes add the strict-offset guard and an exact binary-search lane. No approved backup may depend on a trailer being ordered.

Discovery: copy code/discovery-test.go.txt as ma284_members_test.go next to the pinned base source. It runs native member structs and trailer JSON, plus candidate policies in test only. Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOGC=73, GOMAXPROCS=2, local ext4, CPU affinity 0,1. Run:

    go test -v -count=1 -run '^TestMA284' zeros3.go ma284_members_test.go
    cat raw/repro.log.part-*

Confirmation: use the already patched source and copy the three code/*_test.go files. The frozen stock verifier from MA283 is renamed only. CPU affinity 5,6. Local signed mock responses carry the real trailer encoding and the unchanged proof function:

    go test -v -count=1 -run '^TestMA284(FirstMissingEquivalence|NativeWireProof)$' zeros3.go ma284_members_test.go ma284_stock_test.go ma284_wire_test.go

For the full exact overlay (with MA283 tests and existing DF38/DF40 tests available), use:

    go test -short -v -count=1 -run '^Test(MA283|MA284(FirstMissingEquivalence|NativeWireProof)|DF38ManagedBackup|DF40ManagedBackup)' .
    go test -race -short -v -count=1 -run '^Test(MA283|MA284(FirstMissingEquivalence|NativeWireProof)|DF38ManagedBackup|DF40ManagedBackup)' .
    go vet zeros3.go
    go build zeros3.go

Paired wall data reports the median of seven same-round ratios. A/A uses duplicated unchanged MA283 arms. Pure geometry tested seven widths, four input shapes, two scopes (lookup and JSON+lookup), and four arms. Case 2 is unordered; case 3 has a missing pack tuple last in request order. No real bucket communication or full-site performance claims.
