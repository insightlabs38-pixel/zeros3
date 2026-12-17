# Reproduce DF32

Linux amd64, 4 vCPU class, Go 1.27.0 (go.mod), Python 3.11+ with `boto3` (DF28 client), about 4 GB of scratch.
Corpora, stores and binaries stay outside Git. Run lanes one at a time on an otherwise idle host.

```sh
R=$PWD; W=/tmp/df32; mkdir -p $W/h/c/{yq,helm,rg} $W/h/corpus
git worktree add --detach $W/base 07639e8 && (cd $W/base && go build -o $W/zeros3-base .) && git worktree remove $W/base
CGO_ENABLED=0 go build -trimpath -o $W/zeros3-df32 .        # the DF32 close engine
D=testing-harnesses/deep-frontier

# dev panel: the DF28 signed-S3 workload over the pinned DF20 inputs
python3 -I $D/DF20/fetch.py $W/df20
python3 $D/DF32/ingest.py $W/zeros3-base $W/df20 $W/fix
L="python3 $D/DF32/lane.py"
$L $W/zeros3-base $W/fix $W/r base-plan $W/dev.jsonl                       # incumbent, plan only
GOMEMLIMIT=off $L $W/zeros3-base $W/fix $W/r base-nolimit-plan $W/dev.jsonl # F18-001 diagnosis
$L $W/zeros3-df32 $W/fix $W/r df32-plan $W/dev.jsonl
GOMAXPROCS=2 $L $W/zeros3-df32 $W/fix $W/r df32-plan-p2 $W/dev.jsonl
GOMAXPROCS=1 $L $W/zeros3-df32 $W/fix $W/r df32-plan-p1 $W/dev.jsonl
DF32_VERIFY=1 DF32_READS=$W/fix/sums.json $L $W/zeros3-df32 $W/fix $W/r df32-apply $W/dev.jsonl -- -apply

# frozen holdout (FROZEN.md): helm, ripgrep, yq release families, hashes from DF30
for v in 4.44.1 4.44.2 4.44.3 4.44.5; do curl -fsSL -o $W/h/c/yq/yq-$v https://github.com/mikefarah/yq/releases/download/v$v/yq_linux_amd64; done
for v in 3.16.0 3.16.1 3.16.2 3.16.3; do curl -fsSL https://get.helm.sh/helm-v$v-linux-amd64.tar.gz | tar -xzOf - linux-amd64/helm > $W/h/c/helm/helm-$v; done
for v in 13.0.0 14.0.3 14.1.0 14.1.1; do curl -fsSL https://github.com/BurntSushi/ripgrep/releases/download/$v/ripgrep-$v-x86_64-unknown-linux-musl.tar.gz | tar -xzOf - ripgrep-$v-x86_64-unknown-linux-musl/rg > $W/h/c/rg/rg-$v; done
(cd $W/h/c && grep -E ' (yq|helm|rg)/' $R/$D/DF30/corpus.sha256 | sha256sum -c)
for f in $W/h/c/*/*; do ln -sf $f $W/h/corpus/; done
python3 $D/DF32/ingest.py $W/zeros3-base $W/h/corpus $W/h/fix
for e in base df32; do $L $W/zeros3-$e $W/h/fix $W/h/r $e-plan $W/holdout.jsonl; done
for e in base df32; do GOMAXPROCS=1 $L $W/zeros3-$e $W/h/fix $W/h/r $e-plan-p1 $W/holdout.jsonl; done
for e in base df32; do DF32_VERIFY=1 DF32_READS=$W/h/fix/sums.json $L $W/zeros3-$e $W/h/fix $W/h/r $e-apply $W/holdout.jsonl -- -apply; done

# profile (any store copy): writes a CPU profile of one in-process CLI optimize
go test -c -o $W/p.test . && ZEROS3_DF32_PROFILE_STORE=$W/r/store ZEROS3_DF32_PROFILE_OUT=$W/p.pprof $W/p.test -test.run '^TestDF32Profile$'
go tool pprof -top -nodecount 40 $W/p.test $W/p.pprof

# tests and qualification (Q1 contract)
go test -count=1 -run '^TestDF32' .
scripts/validate.sh fast
Q_OUT=$D/DF32/raw/qual T1_TIMEOUT=40m Q_UPDATE_COSTS=1 scripts/validate.sh root-qualify
```

`raw/runs-dev.jsonl` and `raw/runs-holdout.jsonl` are the rows these lanes wrote on the DF32 host (fields:
`lane.py`). Their labels: `base` incumbent, `adapt` soft limit only, `c1` parallel planning, `c2` + frame memo
(dropped), `c3` the close engine (`df32` above). Timings vary by host; plan digests, planned bytes, applied/written counts and read checks must not.
