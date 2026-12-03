# Reproduce DF30

Linux amd64, Go 1.27.0, Python 3.11+, about 6 GB of scratch. Corpora stay outside Git.

```sh
W=/tmp/df30; R=$PWD; mkdir -p $W/raw $W/c/{yq,kubectl,tf,gosrc,helm,rg,bb}
python3 -I testing-harnesses/deep-frontier/DF20/fetch.py $W/df20 && ln -sfn $W/df20 $W/c/df20
for v in 4.44.1 4.44.2 4.44.3 4.44.5; do curl -fsSL -o $W/c/yq/yq-$v https://github.com/mikefarah/yq/releases/download/v$v/yq_linux_amd64; done
for v in 1.31.0 1.31.1 1.31.2 1.31.3; do curl -fsSL -o $W/c/kubectl/kubectl-$v https://dl.k8s.io/release/v$v/bin/linux/amd64/kubectl; done
for v in 1.9.0 1.9.1 1.9.2 1.9.3; do curl -fsSL https://releases.hashicorp.com/terraform/$v/terraform_${v}_linux_amd64.zip -o $W/tf.zip && unzip -p $W/tf.zip terraform > $W/c/tf/terraform-$v; done
for v in 1.23.0 1.23.1 1.23.2 1.23.3; do curl -fsSL https://go.dev/dl/go$v.src.tar.gz | gzip -dc > $W/c/gosrc/go$v.src.tar; done
for v in 3.16.0 3.16.1 3.16.2 3.16.3; do curl -fsSL https://get.helm.sh/helm-v$v-linux-amd64.tar.gz | tar -xzOf - linux-amd64/helm > $W/c/helm/helm-$v; done
for v in 13.0.0 14.0.3 14.1.0 14.1.1; do curl -fsSL https://github.com/BurntSushi/ripgrep/releases/download/$v/ripgrep-$v-x86_64-unknown-linux-musl.tar.gz | tar -xzOf - ripgrep-$v-x86_64-unknown-linux-musl/rg > $W/c/rg/rg-$v; done
# BusyBox as in DF25/REPRODUCE.md; SQLite fixtures (regenerated: hashes depend on the host SQLite)
python3 -I testing-harnesses/deep-frontier/DF25/make_inputs.py $W/c $W/df20
(cd $W/c && sha256sum -c $R/testing-harnesses/deep-frontier/DF30/corpus.sha256)

go build -o $W/zeros3 . && go test -c -tags df30bench,df25bench,b6bench,b5locality,b1rangeexperiment -o $W/p.test .
export W REPO=$R
# rules 1-5 (ZW3, residuals, demotion, LZRC segments) against the DF29 behaviour (d29 lanes)
LANES=cdc,d29-mixed,def-mixed,d29-archive,def-archive testing-harnesses/deep-frontier/DF30/lanes.sh \
  bb-elf,can-json,sed-tar,sed-txz,can-tgz,tf-elf,gosrc-tar holdout
# rule 6 (near seeds): nn = default without them. Remove earlier def-* lane stores first (completion markers)
LANES=nn-mixed,def-mixed,nn-archive,def-archive testing-harnesses/deep-frontier/DF30/lanes.sh yq-elf,ts-js,grep-tar,can-sqlite,kube-elf near-dev
LANES=nn-mixed,def-mixed,nn-archive,def-archive testing-harnesses/deep-frontier/DF30/lanes.sh rg-elf,bb-elf,can-json,sed-tar,helm-elf,tf-elf,gosrc-tar near-holdout
LANES=def-archive,can-archive testing-harnesses/deep-frontier/DF30/lanes.sh ts-tgz,mime-tgz,can-tgz canon
# compact marker rows: grep -o '{"allocated":[^}]*"wall":[^}]*}' $W/raw/lanes-<family>.log
python3 -I testing-harnesses/deep-frontier/DF30/summarize.py raw/cold-near-holdout.txt raw/lanes-near-holdout.jsonl nn def

# screens and panels (go test -c -o $W/unit.test .)
DF30_SAMPLE=16 DF30_OUT=$W/raw/approx-gate.jsonl DF30_PAIRS=<base:target,...> $W/unit.test -test.run TestDF30ApproxProbe
DF30_ANCHORS=8 DF30_PAIRS=$W/c/kubectl/kubectl-1.31.0:$W/c/kubectl/kubectl-1.31.1 $W/unit.test -test.run TestDF30WindowPanel -test.v
DF30_CANON=<4 .tgz files> $W/unit.test -test.run TestDF30CanonPasses -test.v -test.cpuprofile $W/canon.prof
ZEROS3_B5_COLD=1 DF30_OUT=$W/raw/signed.jsonl DF30_SIGNED=<kubectl .0:.1>,<terraform .0:.1> $W/p.test -test.run '^TestDF30SignedWindowed$'  # root
python3 -I testing-harnesses/deep-frontier/DF30/signed_sum.py raw/signed.jsonl

# qualification: root suite in resumable partitions, then the targeted lanes
go test -c -o $W/q.test . && REPO=$R testing-harnesses/deep-frontier/DF30/qualify.sh $W/q.test $W/qual 10 2
go test -race -count=1 -run 'TestDF30|TestDF25|TestDF29|TestB8' .
go test -run '^$' -fuzz '^FuzzDF30NearEncode$' -fuzztime 120s . ; go test -run '^$' -fuzz '^FuzzDF30ZW3$' -fuzztime 120s .
```
