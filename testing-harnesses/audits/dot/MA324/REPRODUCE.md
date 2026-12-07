MA321 raw zeros3.go SHA-256 fae1544182e34b4fcb186709836271eaf55d7b5843e6eef4a14a2e2821b370bc.
No engine patch; copy code/ma324_pipeline_test.go. Go 1.27, GOMAXPROCS=4,
CPUs 5–8, GOGC=73, Linux ext4. Fixtures are warm local files.

    go test -v -count=1 -run '^TestMA324' zeros3.go ma324_pipeline_test.go
    go test -race -v -count=1 -run '^TestMA324PipelineSmallOrError$' zeros3.go ma324_pipeline_test.go

Arms 0 and 2 stock, 1 copy and one hash worker, 3 two workers, 4 four.
Times include one native file open/read, but no server or sync transfer.
