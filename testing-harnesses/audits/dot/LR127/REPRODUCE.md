# Reproduce LR127
Use the frozen cumulative engine through MA189, SHA-256
`8c1cea83e1d1353b6cad27ea7dad79ebdcddbfcbf2b4ab6a295dbc36e858882e`.
Build LR126's local harness first from its code folder, including
lr7_test.go, lr126_model_test.go, lr126_native_test.go and the generated
lr126_generated_test.go. Add LR127/code/lr127_test.go.txt as lr127_test.go.

```bash
(cd work; GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false" go test -c -o ../lr127.test)
GOMAXPROCS=1 LR126_OLD=/path/to/older.tgz LR126_NEW=/path/to/newer.tgz \
  ./lr127.test -test.v -test.run '^TestLR127$'
```

Use all four pinned input pairs from raw/inputs.sha256, obtainable with
the LR126 instructions. The pre-grace calendar and early fixed panels
use calendar-test.go.txt and fixed-test.go.txt in place of lr127_test.go.
Only one LR127 model file should be used at once.

The native append check uses just the frozen zeros3.go, go.mod from LR125,
and lr127_native_test.go.txt plus store_test_shim.go.txt renamed to .go
in a separate directory. Run `go test -v -run '^TestLR127SealLedger$'`
on ext4 (the same-file assertion specifically tests the hard link path).
It does not need the model or private corpus data.

To unpack receipts: `cat raw/receipts.tar.gz.* | tar -xz`.
