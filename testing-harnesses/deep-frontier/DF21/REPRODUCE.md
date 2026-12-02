# Reproduce DF21

Linux amd64, Go 1.27.0 (`go.mod`), Python 3.11+, `taskset`, `strace`
(read traces), root for the cgroup-v1 memory lanes. Recorded host: 4 vCPUs,
15 GiB RAM, ext4 (4 KiB blocks). Generated stores and fixtures stay outside
Git.

## A0b: repaired baseline tests

```sh
go test -count=1 -run '^(TestRepWireKindNumbers|TestRepWireCorruptionMatrix|TestFB01RX14Engine|TestFBJ2IncompleteWatermarkEvidence|TestB9)' .
# External fixtures (DF0 lua/curl pins from DF0/corpus.json, DF9 libiconv pins from DF9/fixtures.tsv):
ZEROS3_DF10_DF0=$fx/df0 ZEROS3_DF10_DF9=$fx/df9 go test -count=1 \
  -run '^(TestDF10ExplicitArchiveHeaders|TestDF10ArchiveSparseGeometry|TestDF11Development)$' .
(cd testing-harnesses && go run ./harness/toc_check -file ../zeros3.go && go run ./harness/toc_check -file ../zeros3_test.go)
```

## A0: integrated locator

```sh
go test -count=1 -run '^TestDF21Locator' .                    # differential, damage, purge, crash, lifecycle, hostile
go test -race -count=1 -run '^(TestDF21Locator|TestFB03_Loc|TestDF18Runs)' .
ZEROS3_LOCATOR_RESIDENT=64 go test -count=1 .                  # whole suite with runs forced on
python3 -I testing-harnesses/deep-frontier/DF20/fetch.py $w/corpus   # 40 objects, SHA-256 checked
ZEROS3_DF21_CORPUS=$w/corpus go test -count=1 -run '^TestDF21LocatorCorpusDedup$' -v .
go test -c -o $w/scale.test .
sh testing-harnesses/deep-frontier/DF21/scale.sh $w/scale.test $w $w/scale   # one process per lane, nothing else running
python3 -I $w/summ.py $w/scale/*.log                           # see raw/scale/summary.txt
```

`ZEROS3_LOCATOR_RESIDENT=N` sets the resident record bound (0: every
level resident, the pre-DF21 locator; used only for A/B).
`ZEROS3_LOCATOR_ROW_CACHE_KIB` sizes the row cache (default 4096).

## Layout, compaction and the remote model

```sh
go test -c -o $w/cand.test .
# lanes.sh CPUS POLICY/PLACE...: one TestDF20Lifecycle per lane with DF21 topology,
# strace read traces and per-phase object operations (edit w= and the corpus path).
TAG=screen sh testing-harnesses/deep-frontier/DF21/lanes.sh 0,1 eager/full scoped/full settle/incremental compress/full &
TAG=screen sh testing-harnesses/deep-frontier/DF21/lanes.sh 2,3 eager/incremental scoped/incremental deferred/full raw/full
ZEROS3_DF21_CONSOLIDATE=0 TAG=... ...                          # incremental placement without consolidation
ZEROS3_DF20_MAXDELAY=3 TAG=... ... settle/incremental          # bounded-delay settle
python3 -I testing-harnesses/deep-frontier/DF21/summarize.py $w/r/screen.jsonl
python3 -I testing-harnesses/deep-frontier/DF21/remote_model.py $w/r/screen-trace.jsonl $w/r/screen.jsonl
# Frozen held-out confirmation (FROZEN.md): pairs B/C, I/B, C/I, D3/C on disjoint CPU pairs, SET=holdout
python3 -I testing-harnesses/deep-frontier/DF21/verdict.py $w/r
```
