# Reproduce LR147

MA225 engine SHA-256:
`0341c4d2d7c6e0b806ea8f881cd89aa916db20adf838b869264249cb28c5a7da`.
Copy code/lr147_digest_test.go.txt as lr147_digest_test.go in a clean
scratch copy adjacent to zeros3.go. With Go 1.27 and two pinned CPUs:
```sh
GOMAXPROCS=2 GOGC=73 GOFLAGS='-p=1 -buildvcs=false' go test -v -count=1 \
  -run '^TestLR147' zeros3.go lr147_digest_test.go
```
Two GCs per sample empty encoder-pool state; automatic GC is disabled
during the panel. Compare mode 1 to 0, and duplicate stock 2 to 0 for
A/A. Mode 3 materializes the exact portable frame then hashes it.
