# Reproduce LR126
Use a standalone Go source tree through MA188, SHA-256
`99a599714c65fef386a45d6754e141a3f26bbbafd6e3d52390176a0727e0ddf4`.
Use the Go 1.27.0 Linux/amd64 toolchain, go.mod.txt and put_test.go.txt
from LR125. The original helper lr7_test.go is copied unchanged from LR7.
The test generator extends the helper in a separate source file.

```bash
mkdir work
cp "$ENGINE" work/zeros3.go
cp "$LR125/code/go.mod.txt" work/go.mod
cp "$LR125/code/put_test.go.txt" work/put_test.go
for file in lr7 lr126_model lr126_native; do
  cp "$AUDIT/code/${file}_test.go.txt" "work/${file}_test.go"
done
python3 "$AUDIT/code/extend.py"
(cd work; gofmt -w lr126*test.go; GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false" go test -c -o ../lr126.test)
GOMAXPROCS=1 ZEROS3_LOCATOR_RESIDENT=0 LR126_NATIVE=1 \
  LR126_OLD=/path/to/older-release.tgz LR126_NEW=/path/to/newer-release.tgz \
  ./lr126.test -test.v -test.run '^TestLR126$'
```

Use the four exact pairs in raw/inputs.sha256. Download curl/libarchive
with LR118/code/download-confirm.sh; jq/lz4 use the pinned tag tarballs
and filenames documented in LR110. Compare input hashes before running.
The output columns describe wire bytes, rounded allocation byte-epochs,
live pack-epochs and new-root fanout, with a digest of the retained graph.
The subsequent ext4 panel materializes tick 30 at 512 KiB/50% dead using
native pack builder and real OpenStore, with five timed local opens for
each placement and exact full-body CAS proofs. Do not run it on a user store.
