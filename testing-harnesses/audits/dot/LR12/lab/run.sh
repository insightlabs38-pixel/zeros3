#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1")
go=$(realpath "$2")
work=$(realpath -m "$3")
here=$(cd "$(dirname "$0")" && pwd)
pin=923d85ad260e35c603cdb0a66255267dc7682605
export GOMAXPROCS=4
mkdir -p "$work"/{input,raw}
cd "$work"
while read -r n url; do
    if [[ ! -f "input/$n.tar.gz" ]]; then
        curl -fLSs --max-time 180 "$url" -o "input/$n.tmp"
        mv "input/$n.tmp" "input/$n.tar.gz"
    fi
done <<'URLS'
go-0 https://go.dev/dl/go1.25.0.src.tar.gz
go-1 https://go.dev/dl/go1.25.1.src.tar.gz
go-2 https://go.dev/dl/go1.25.2.src.tar.gz
kube-0 https://codeload.github.com/kubernetes/kubernetes/tar.gz/refs/tags/v1.31.0
kube-1 https://codeload.github.com/kubernetes/kubernetes/tar.gz/refs/tags/v1.31.1
kube-2 https://codeload.github.com/kubernetes/kubernetes/tar.gz/refs/tags/v1.31.2
python-0 https://www.python.org/ftp/python/3.13.0/Python-3.13.0.tgz
python-1 https://www.python.org/ftp/python/3.13.1/Python-3.13.1.tgz
python-2 https://www.python.org/ftp/python/3.13.2/Python-3.13.2.tgz
URLS
while read -r n id; do
    if [[ ! -f "input/$n.tar.gz" ]]; then
        git -C "$repo" archive --format=tar.gz --prefix=repo/ "$id" > "input/$n.tar.gz"
    fi
done <<ARCHIVES
dev-0 48f26a382e7d17e25d8c103a8df2f68284f38b4a
dev-2 $pin
ARCHIVES
sha256sum -c "$here/../raw/inputs.sha256" "$here/../raw/followup-inputs.sha256"
cp "$here"/{FROZEN.md,prep.py,lr12lab.go,lr12_test.go,followup_test.go,namespace.py} .
sha256sum -c "$here/freeze.sha256"
git -C "$repo" show "$pin:zeros3.go" >base.go.txt
printf '%s  base.go.txt\n' 1bcf2c86335c546006a95e2db044c9c12505aa8360fb940c9c9bef6db7b324c0 | sha256sum -c -
cp base.go.txt zeros3.go
git apply --check "$here/protocol-lab.patch"
git apply "$here/protocol-lab.patch"
cp zeros3.go expected.go.txt
python3 prep.py base.go.txt zeros3.go
"$(dirname "$go")/gofmt" -w zeros3.go
cmp zeros3.go expected.go.txt
"$go" test -c -o lr12.test zeros3.go lr12lab.go lr12_test.go
LR12_SCREEN=1 ./lr12.test -test.v -test.timeout=4m >raw/screen.log
./lr12.test -test.v -test.timeout=4m >raw/holdout.log
python3 "$here/summarize.py" raw/screen.log >raw/screen.tsv 2>raw/screen-gate.tsv
python3 "$here/summarize.py" raw/holdout.log >raw/holdout.tsv 2>raw/gate.tsv
"$go" test -v -count=1 -run '^TestLR12Followup' zeros3.go lr12lab.go lr12_test.go followup_test.go >raw/followup.log
(cd raw; python3 "$here/sensitivity.py" >sensitivity.tsv)
python3 namespace.py
"$(dirname "$go")/gofmt" -w namespace_test.go
"$go" test -v -count=1 -run '^TestLR12NamespaceSensitivity$' zeros3.go lr12lab.go lr12_test.go followup_test.go namespace_test.go >raw/namespace.log
LR12_SCREEN=1 "$go" test -race -count=2 -run '^TestLR12(Study|CodecBoundaries)$' -v zeros3.go lr12lab.go lr12_test.go >raw/race.log
