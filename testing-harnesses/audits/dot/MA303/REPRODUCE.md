Base raw zeros3.go SHA-256 10dda2d5ddaed502b6ce1455fcefaca7294b739dc6b7636ec9f6e62ec38637d4
(MA300 on DF47). Selected patch output bb50142568fd933920cb4107309293597f35a3d338545d58d2cbb707bead5ad5.
Copy code/*_test.go. Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOMAXPROCS=2,
GOGC=73, CPUs 3,4, ext4 for signed test stores.

    go test -short -v -count=1 -run '^Test(MA303|ListParts_Pagination)' .
    go test -race -short -v -count=1 -run '^Test(MA303(ListPartsWire|SignedListPartsLargePage)|ListParts_Pagination)' .
    go vet zeros3.go
    go build zeros3.go

Arm 0 and 2 are stock; arm 1 fixed XML; arm 3 stock+pre-size. First preview had
three arms and limited synthetic ETag widths; raw/wire.log covers that patch.
Signed route uses prepopulated immutable part metadata (no synthetic signing
shortcut); the unchanged native upload and restart flow is tested separately.
