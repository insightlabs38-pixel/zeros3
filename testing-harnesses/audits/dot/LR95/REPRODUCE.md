# LR95 methods

Use the MA157 cumulative source (180f30ac…8c90) with Go 1.27. In
a temporary module, copy the source as zeros3.go and use the native
DF22/23/33 test fixtures from the frozen base. Reuse the MA157
native_local_test.go and generated instrumentation modes from its
REPRODUCE.md (generate the modes from the LR93 predecessor).
Set MA157_DICT_INPUT to the LR92 OpenStack fixture with the
hash from MA157/raw/corpus-sha256.txt. Add LR95's *_test.go.

Run, with GOMAXPROCS=2 on a pinned pair if possible:

```sh
go test -v -count=3 -run '^TestLR95VerifiedHedge$'
go test -v -count=2 -run '^TestLR95OtherVerifiedCopy$'
go test -race -v -run '^TestLR95(VerifiedHedge|OtherVerifiedCopy)$'
python3 src/model.py
```

The HTTP test servers are local and shaped. Existing digest proof
checks both copies. Code logs the visible winner and separately the
time by which all attempts have finished. No process is canceled
mid-reader. Rebuild the table with src/summarize.py on concatenated
repeat.log and copies-traffic.log.
