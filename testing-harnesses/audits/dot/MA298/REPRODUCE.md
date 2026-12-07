Base: closed DF47 selected through MA296, raw zeros3.go SHA-256 2437f6fe4c4af0fa127c5fdbd07dbffa8f799b6502a2cce57d9e621a34d46b86. Apply patches/selected.patch for source SHA-256 9e6e387ce59352316e68bb33f07026c007cb9489a2459ee88b1413a66c5cc927. Copy code/*_test.go. Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOMAXPROCS=2, GOGC=73, local ext4. Local timing on CPUs 0,1, full focused tests on 3,4.

    go test -v -count=1 -run '^TestMA298' zeros3.go ma298_stock_test.go ma298_native_test.go

Arms 0/2 are frozen stock. For the original factored ablation apply patches/factored-preview.patch instead (never both). Initial minor build type mismatches were corrected before reported measurements. Closed native full overlay qualification:

    go test -short -v -count=1 -run '^Test(MA298SinglePageSemantics|DF22Remote(OffloadReadRecallCollect|RangeFaults)|DF23.*(Page|Disk)|DF38ManagedBackupSurvivesCollect)$' .
    go test -race -short -v -count=1 -run '^Test(MA298SinglePageSemantics|DF22Remote(OffloadReadRecallCollect|RangeFaults)|DF23.*(Page|Disk)|DF38ManagedBackupSurvivesCollect)$' .
    go vet zeros3.go
    go build zeros3.go

Published files do not change cache size, eviction/admission policy, signing, storage format or get range behavior. All remote operations in the test target local loopback.
