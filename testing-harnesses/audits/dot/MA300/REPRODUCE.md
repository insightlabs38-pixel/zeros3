Base: selected MA298 on closed DF47, raw zeros3.go SHA-256 9e6e387ce59352316e68bb33f07026c007cb9489a2459ee88b1413a66c5cc927. Apply patches/selected.patch for SHA-256 10dda2d5ddaed502b6ce1455fcefaca7294b739dc6b7636ec9f6e62ec38637d4. Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOMAXPROCS=2, CPUs 0,1, GOGC=73, local ext4.

Copy code/*_test.go. The frozen stock helper comes from the pinned source and is renamed only.

    go test -v -count=1 -run '^TestMA300MultipartETagDifferential$' zeros3.go ma300_stock_test.go ma300_etag_test.go

Timings first ran on the identical ETag hunk prior to a disjoint remote-page rebase from MA296 to MA298. Arm 0 and 2 are stock, arm 1 the candidate, seven matched rounds. The integrated selected source with MA298 was then tested via:

    go test -short -v -count=1 -run '^Test(MA300MultipartETagDifferential|Multipart_(HappyPath|SinglePart|ETag|ReplacedPart|CompletionValidation|Concurrency_Complete|DeepVerifyAfterCompletion))' .
    go test -race -short -v -count=1 -run '^Test(MA300MultipartETagDifferential|Multipart_(HappyPath|SinglePart|ETag|ReplacedPart|CompletionValidation|Concurrency_Complete|DeepVerifyAfterCompletion))' .
    go vet zeros3.go
    go build zeros3.go

No persisted bytes, S3 API, or safety checks altered.
