# Reproduce LR160

Use exact MA252 SHA-256 `07a02e3744092941709c82ac6d7e7488b8a4aec4b9969c5e0e817d497f1bcb0e` and the original closed DF46 root tests. Make a separate source copy and apply MA255's frame-writer-only.patch, without regenerating its digests for this analysis. Point LR160_TRANSPORT at that file. Copy lr160_dependencies_test.go without .txt.
```sh
go test -v -count=1 -run '^TestLR160ProducerPerturbations$'
```
The test runs the native DF45 analyzer on isolated source strings, does not write candidate sources, and does not run those strings as engines. Outputs name the changed semantic closure declarations. Go 1.27, GOGC=73, GOMAXPROCS=2, two CPUs. Validate the archive's split SHA-256 hashes.
