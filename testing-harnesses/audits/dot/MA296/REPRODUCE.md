Base: closed DF47 and MA295 selected overlay, zeros3.go SHA-256 efba7b51ec9b7faac2969ae282263191299658f2ac51350f1d5998c1944ea0f5. Apply patches/selected.patch to obtain 2437f6fe4c4af0fa127c5fdbd07dbffa8f799b6502a2cce57d9e621a34d46b86. Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOMAXPROCS=2, GOGC=73, CPU affinity 5,6; local ext4 scratch.

    go test -v -count=1 -run '^TestMA296' zeros3.go ma296_page_test.go

Native signed fixture arms 0/2 collect the original full list then count, arm 1 invokes the private visitor and counts. Forced GC separates retained from total allocation, and KeepAlive forces stock list retention when sampled. The first fixture used a malformed backup ID; its evidence is retained separately, excluded from the table and replaced with a time-prefixed valid identifier. The corrected fixture validates both the late failure and the full dry-run path.

In the full pinned overlay including the MA295 tests:

    go test -short -v -count=1 -run '^Test(MA296NoExternalCommitBeforeFinalPage|MA295.*|DF38ManagedBackupSurvivesCollect|DF40ManagedBackupSealed|DF22RemoteOffloadReadRecallCollect)$' .
    go test -race -short -v -count=1 -run '^Test(MA296NoExternalCommitBeforeFinalPage|MA295.*|DF38ManagedBackupSurvivesCollect|DF40ManagedBackupSealed|DF22RemoteOffloadReadRecallCollect)$' .
    go vet zeros3.go
    go build zeros3.go

No real bucket, real deletion or durable mutation used in measurement.
