#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5305/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
tool=/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go;export PATH="$tool/bin:$PATH";test "$(go version)" = "go version go1.27.0 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
test "$(git hash-object owner247/zeros3.go)" = 022cfe98d3b9732637255e36028201648bcdcb7b
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/lease-recipient5305.XXXXXX");trap 'rm -rf -- "$build"' EXIT
mkdir "$build/lease" "$build/fixture"
cp owner247/zeros3.go studies/5305/reference_test.go "$build/"
cp studies/5291/ledger.go "$build/lease/"
(cd "$build/lease";patch --fuzz=0 -p1 <"$r/studies/5303/reader-pins.patch";sed -i 's/^package main$/package lease/' ledger.go)
printf 'module zs-local-reference\n\ngo 1.27\n' >"$build/go.mod"
python - "$build/fixture" <<'PY'
import zipfile,sys,pathlib
p=pathlib.Path(sys.argv[1])
with zipfile.ZipFile('studies/5290/out/lease-fixture.zip') as z:
 for n in z.namelist():
  q=p/n;assert q.resolve().is_relative_to(p.resolve());q.parent.mkdir(parents=True,exist_ok=True);q.write_bytes(z.read(n))
PY
export ZS_ARCHIVE_INPUT5305="$build/fixture"
set +e
(cd "$build";GOGC=90 go test -v -run '^TestBorrowedNativeRecipient5305$' -timeout=15m zeros3.go reference_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-stage.exit";echo "$rc" >"$out/native-reference.exit";exit "$rc"
