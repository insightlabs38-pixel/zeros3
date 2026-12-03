# Reproduce DF28

Linux amd64, Go 1.27.0, Python 3.11 with boto3 1.35.99. Corpora and binaries stay outside Git.

```sh
w=/tmp/df28; mkdir -p $w/runs $w/ext
python3 -I testing-harnesses/deep-frontier/DF20/fetch.py $w/df20
git worktree add $w/basewt e8e86c5            # starting engine (DF27 close)
cp zeros3_df28_scale_linux_test.go $w/basewt/  # test-only file, engine untouched
(cd $w/basewt && go build -o $w/zeros3-base . && go test -c -o $w/base.test .)
go build -o $w/zeros3-cand . && go test -c -o $w/cand.test .

# correctness (also in the root suite)
go test -count=1 -run '^Test(DF28|F12|F14)' .

# 1. lifecycle lanes (one at a time); compare with DF24/summarize.py
for b in base cand; do for set in dev holdout; do
  env ZEROS3_DF20_ROOT=$w/df20 ZEROS3_DF20_PLACE=incremental ZEROS3_DF20_SET=$set ZEROS3_DF20_POLICY=eager \
    python3 testing-harnesses/deep-frontier/DF20/run.py $w/runs/r.jsonl $w/runs/$b-$set.log -- \
    $w/$b.test -test.run '^TestDF20Lifecycle$' -test.v -test.timeout 3h
done; done
python3 testing-harnesses/deep-frontier/DF24/summarize.py $w/runs/base-dev.log $w/runs/cand-dev.log

# 2. scaling ladder
for b in base cand; do ZEROS3_DF28_SCALE=64,256,1024 $w/$b.test -test.run '^TestDF28Scale$' -test.v | grep DF28_SCALE; done

# 4. signed S3 lane and backup control (RustFS 1.0.6 zip, restic 0.17.3 from their GitHub releases)
L=testing-harnesses/deep-frontier/DF28
python3 $L/s3lane.py zeros3 $w/zeros3-base $w/df20 $w/s3w $w/runs/s3.jsonl --maint
python3 $L/s3lane.py zeros3 $w/zeros3-cand $w/df20 $w/s3w $w/runs/s3.jsonl --maint
python3 $L/s3lane.py rustfs $w/ext/rustfs/rustfs $w/df20 $w/s3w $w/runs/s3.jsonl
$L/restic_lane.sh $w/ext/restic $w/df20 $w/rw
```

Lane 3 (cold planning profile) used a scratch test that opened the ingested S3-lane store and called
`AuthorityOptimize(ctx, OptimizePolicy{})` under `runtime/pprof`, with and without the unexported
`noWarmVerify` control; `TestDF28WarmVerifyExact` is the committed equality check of the two paths.
