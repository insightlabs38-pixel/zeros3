# Reproduce F12

All commands assume a ZeroS3 clone with `origin/audit/df-f7-f14` fetched and Go 1.27.0.
`F12` below is this directory (`testing-harnesses/audits/F12`). Nothing contacts a real remote;
the remote tests use the in-process ZeroS3 server of the DF22 tests.

```
git worktree add --detach /tmp/f12src e8e86c5
cp F12/code/zeros3_f12_*_test.go /tmp/f12src/   # the disk-cache overlay uses a helper from the close overlay
cd /tmp/f12src
```

Source inventory (writes raw/srcmap/*.tsv):

```
cd F12/code/srcmap && go run . -src /tmp/f12src/zeros3.go -out ../../raw/srcmap && go run . -refs /tmp/f12src -out ../../raw/srcmap
```

F12-001, scoped slice cost (sizes are families; contents = 4 x families):

```
go test -c -o f12.test . && ZEROS3_F12_SLICE=1 ZEROS3_F12_SLICE_N=64,256,1024 ZEROS3_F12_OUT=scale.jsonl ./f12.test -test.run TestF12ScopedSliceScaling -test.v -test.count=1
```

Add `ZEROS3_F12_PROF=p` for CPU profiles (`p-N.pprof` scoped, `p-whole-N.pprof` whole), then
`go tool pprof -top -cum f12.test p-256.pprof`.

F12-002, Close and the remote client (fails at e8e86c5):

```
go test -count=1 -run TestF12CloseReleasesRemoteClient -v .
```

F12-003, plan determinism:

```
ZEROS3_F12_DET=1 go test -count=1 -run TestF12PlanDeterminism -v .
```

F12-004, disk-cache handles (the second run exhausts a 20,000-handle limit; set N above `ulimit -n`):

```
ZEROS3_F12_DISKCACHE=1 go test -count=1 -run TestF12RemoteDiskCacheHandles -v .
ZEROS3_F12_DISKCACHE=1 ZEROS3_F12_DISKCACHE_N=21000 go test -count=1 -run TestF12RemoteDiskCacheHandles -v .
```

Patches: apply to a fresh worktree as patches/README.md says (F12-004 after F12-002), then run the
verification command listed for each. Expected results are in raw/patch001, raw/patch002 and
raw/patch004.
