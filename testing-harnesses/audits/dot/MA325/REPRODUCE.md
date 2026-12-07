Use MA321 raw zeros3.go SHA-256 fae1544182e34b4fcb186709836271eaf55d7b5843e6eef4a14a2e2821b370bc.
Copy code/*_test.go. Go 1.27, GOMAXPROCS=4, GOGC=73, CPUs 5–8, warm ext4.

    go test -v -count=1 -run '^TestMA325' zeros3.go ma324_pipeline_test.go ma325_slab_test.go ma325_native_test.go
    go test -race -v -count=1 -run '^TestMA325SmallAndError$' zeros3.go ma324_pipeline_test.go ma325_slab_test.go ma325_native_test.go

Arms 0,2 selected serial; 1 MA324 copy-based parallel; 3 512 KiB 2 workers;
4 1 MiB 4 workers; 5 2 MiB 4 workers. Last column total tail bytes copied.
No remote endpoint or synthetic synchronization delay.
