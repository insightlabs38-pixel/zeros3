# Reproduce DF11

Use the same pinned stores and strongest DF10 execution schedule.
Gathering ideal code lengths and encoding every candidate in the
catalog is a compile-time operation. Signed readers consume native
authority records after staging, proof and physical finalization.

```sh
df=testing-harnesses/deep-frontier/DF11
scratch=/tmp/zeros3-df11
mkdir -p "$scratch"
python3 "$df/fetch.py" confirmation "$scratch/a"
python3 "$df/fetch.py" confirmation "$scratch/b" --reverse
git show f83154d:zeros3.go > "$scratch/zeros3-df10.go"
export GOMAXPROCS=2 ZEROS3_DF11_OLD="$scratch/zeros3-df10"
go build -o "$ZEROS3_DF11_OLD" "$scratch/zeros3-df10.go"
go test -c -o "$scratch/df11.test" .
ZEROS3_DF11_CONFIRM="$scratch/a" "$scratch/df11.test" -test.v -test.run '^TestDF11Confirmation$' -test.timeout=14m > "$scratch/a.log"
ZEROS3_DF11_CONFIRM="$scratch/b" ZEROS3_DF11_REVERSE=1 "$scratch/df11.test" -test.v -test.run '^TestDF11Confirmation$' -test.timeout=14m > "$scratch/b.log"
python3 "$df/summarize.py" "$scratch/a.log" "$scratch/b.log"
```

Development fixtures reuse the DF0 Lua and DF9 libiconv pins.
Set `ZEROS3_DF10_DF0` and `ZEROS3_DF10_DF9` as in DF10.
Use `TestDF11Development` for the matched rewrite matrix.
Use the focused race check for the native encoder selection.

```sh
go test -race -v -count=1 -run '^(TestDF11NativeConfiguration|TestDF10ExactChainDifferential)$' -timeout 7m .
go build -o "$scratch/zeros3" zeros3.go
```
