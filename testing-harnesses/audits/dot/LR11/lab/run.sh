#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1"); go=$(realpath "$2"); work=$(realpath -m "$3")
here=$(cd "$(dirname "$0")" && pwd)
pin=923d85ad260e35c603cdb0a66255267dc7682605
export GOMAXPROCS=4
mkdir -p "$work"/{input,raw}
cd "$work"
while read -r name url; do
    if [[ ! -f "input/$name.tar.gz" ]]; then
        curl -fLSs --max-time 180 "$url" -o "input/$name.tmp"
        mv "input/$name.tmp" "input/$name.tar.gz"
    fi
done <<'URLS'
go-1 https://go.dev/dl/go1.25.1.src.tar.gz
kube-1 https://codeload.github.com/kubernetes/kubernetes/tar.gz/refs/tags/v1.31.1
python-1 https://www.python.org/ftp/python/3.13.1/Python-3.13.1.tgz
URLS
if [[ ! -f input/dev-2.tar.gz ]]; then
    git -C "$repo" archive --format=tar.gz --prefix=repo/ "$pin" >input/dev-2.tar.gz
fi
sha256sum -c "$here/../raw/input.sha256"
cp "$here"/{FROZEN.md,prep.py,lr11_test.go,diskgen.py,geometry_test.go} .
sha256sum -c "$here/freeze.sha256"
git -C "$repo" show "$pin:zeros3.go" >base.go.txt
printf '%s  base.go.txt\n' 1bcf2c86335c546006a95e2db044c9c12505aa8360fb940c9c9bef6db7b324c0 | sha256sum -c -
cp base.go.txt zeros3.go
git apply --check "$here/admission-lab.patch"
git apply "$here/admission-lab.patch"
cp zeros3.go admission-checked.go.txt
python3 prep.py base.go.txt zeros3.go
"$(dirname "$go")/gofmt" -w zeros3.go
cmp zeros3.go admission-checked.go.txt
"$go" test -c -o lr11.test zeros3.go lr11_test.go
LR11_SCREEN=1 ./lr11.test -test.v >raw/screen.log
./lr11.test -test.v >raw/holdout.log
(cd raw; python3 "$here/summarize.py" >summary.tsv)
python3 diskgen.py
"$go" test -count=1 -run '^TestLR11Disk$' -v zeros3.go lr11_test.go disk_test.go >raw/disk.log
"$go" test -count=1 -run '^TestLR11Geometry$' -v zeros3.go lr11_test.go geometry_test.go >raw/geometry.log
(cd raw; python3 "$here/geom.py" >geometry.tsv)
LR11_SCREEN=1 "$go" test -race -count=2 -run '^TestLR11(Study|Pending)$' -v zeros3.go lr11_test.go >raw/race.log
