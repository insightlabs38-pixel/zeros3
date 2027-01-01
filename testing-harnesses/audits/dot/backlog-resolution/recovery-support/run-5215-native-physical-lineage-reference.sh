#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5215/out
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5215="$r"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
if [[ ! -f owner243/zeros3.go ]];then mkdir -p owner243;python - <<'PY'
import urllib.request,hashlib,pathlib
u='https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/fb8fe5649107d1bd2f06633dc3c3a3bb07aae2e5/zeros3.go';b=urllib.request.urlopen(u,timeout=60).read();assert hashlib.sha256(b).hexdigest()=='e811288b7fcfd8c044092b9557a6bbff2d7b00a2fbfc8abd92e52393a4f685cb';pathlib.Path('owner243/zeros3.go').write_bytes(b)
PY
fi
test "$(git hash-object owner243/zeros3.go)" = 6f5741f0d18cad7c1c7cc4a8ace186d51525c23b
test "$(cat studies/5073/out/qualification.exit)" = 0
sha256sum -c "$out/inputs.sha256"
python studies/5215/restore_fixture.py fixtures/iceberg5215 studies/5215/out
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
w=$(mktemp -d "$TMPDIR/catalogcarrier5215.XXXXXX");trap 'rm -rf -- "$w"' EXIT
cp owner243/zeros3.go owner_helpers1467_test.go studies/5215/reference_test.go "$w/"
patch --fuzz=0 -p1 -d "$w" <studies/5073/out/candidate.patch
test "$(git hash-object "$w/zeros3.go")" = ff2b90c8d0aa96b6cf1c6877d905d157a0070d62
echo 'ff2b90c8d0aa96b6cf1c6877d905d157a0070d62' >"$out/reference-engine.txt"
go version >"$out/go-version.txt"
set +e
(cd "$w";go test -v -timeout 20m -run '^TestPhysicalMixedLineage5215$' *.go) >"$out/native-reference.txt" 2>"$out/native-reference-error.txt"
rc=$?;echo "$rc" >"$out/native-reference.exit";exit "$rc"
