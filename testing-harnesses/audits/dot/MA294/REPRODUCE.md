Base: selected MA293 on closed DF47. Raw zeros3.go SHA-256 5063cfbdbcec9dba437e017824f5cd2326f178df6e334fcb588b80eddfcaeb61. Apply patches/bitmap-preview.patch in an isolated directory (output SHA-256 45bde836220ae684d66706e44f9dc7fa4b183bd9af7caa41243d16425eb9a7d7). No selection to main audit chain.

Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOMAXPROCS=2, CPUs 3,4, GOGC=73, ext4 scratch. Copy code/*_test.go next to the isolated source.

    go test -v -count=1 -run '^TestMA294' zeros3.go ma294_parity_test.go ma294_stock_test.go ma294_native_test.go

Stock reference uses the exact prior MA293 logic and canonical body proof. The reference and candidate outputs are converted to common flags only in differential checks, not in the measured whole operation. Arm 0/2 are stock A/A, 1 is the native-layout bitmap preview. The complete-source integration gate was not run because the preview was not selected; local generated and native-file proof tests completed.
