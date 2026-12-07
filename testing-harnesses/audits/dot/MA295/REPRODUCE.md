Base: selected MA293 on closed DF47, zeros3.go SHA-256 5063cfbdbcec9dba437e017824f5cd2326f178df6e334fcb588b80eddfcaeb61. Apply patches/selected.patch to obtain efba7b51ec9b7faac2969ae282263191299658f2ac51350f1d5998c1944ea0f5. Go 1.27, GOMAXPROCS=2, GOGC=73, GOFLAGS='-p=1 -buildvcs=false', ext4 scratch. Copy code/ma295_list_test.go.

    go test -v -count=1 -run '^TestMA295(RemoteListDecodeDifferential|RemoteListNativePagination)$' zeros3.go ma295_list_test.go
    go test -v -count=1 -run '^TestMA295SignedPageDecodeCost$' zeros3.go ma295_list_test.go

First ran on CPUs 3,4; signed page timing on 0,1. Only same-process loopback and manual bodies. Ratios are medians across six matched rounds, native transport observations are 9 calls per arm. Existing inventory/remote tests in the pinned full overlay:

    go test -short -v -count=1 -run '^Test(MA295.*|DF38ManagedBackupSurvivesCollect|DF40ManagedBackupSealed|DF22RemoteOffloadReadRecallCollect)$' .
    go test -race -short -v -count=1 -run '^Test(MA295.*|DF38ManagedBackupSurvivesCollect|DF40ManagedBackupSealed|DF22RemoteOffloadReadRecallCollect)$' .
    go vet zeros3.go
    go build zeros3.go

Exact race runs were performed before adding the timing-only signed-page routine, which independently passed. Tests retain byte-limit, pagination, time filtering and fail-closed behavior; no format or public API change.
