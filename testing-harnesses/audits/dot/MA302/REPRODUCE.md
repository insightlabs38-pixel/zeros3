Base raw zeros3.go SHA-256 10dda2d5ddaed502b6ce1455fcefaca7294b739dc6b7636ec9f6e62ec38637d4 (MA300 on closed DF47).
Apply patches/recent-span-preview.patch, copy code/ma302_pair_test.go to the repository root.
Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOMAXPROCS=2, GOGC=73, CPUs 0,1, ext4 temporary stores.

    go test -short -v -count=1 -run '^TestMA302NativeCompletionPairs$' .

Ring is arm 1; arms 0 and 2 are unchanged lookup with the test toggle disabled.
Verification work, part uploads and final GETs are not timed.
