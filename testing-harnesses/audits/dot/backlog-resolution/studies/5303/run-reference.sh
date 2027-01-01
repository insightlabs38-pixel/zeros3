#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/../..");cd "$r"
tool=/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go
d=$(mktemp -d /tmp/lease5303.XXXXXX);trap 'rm -rf -- "$d"' EXIT
cp studies/5291/ledger.go studies/5291/ledger_test.go studies/5303/pin_test.go "$d/"
(cd "$d";patch --fuzz=0 -p1 <"$r/studies/5303/reader-pins.patch")
mkdir "$d/fixture"
python - "$d/fixture" <<'PY'
import zipfile,sys,pathlib
p=pathlib.Path(sys.argv[1])
with zipfile.ZipFile('studies/5290/out/lease-fixture.zip') as z:
 for n in z.namelist():
  q=p/n;assert q.resolve().is_relative_to(p.resolve());q.parent.mkdir(parents=True,exist_ok=True);q.write_bytes(z.read(n))
PY
export ZS_LEASE_FIXTURE="$d/fixture" ZS_GO_ROOT="$tool" GOCACHE=/tmp/zs-dec31-gocache GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
set +e
(cd "$d";"$tool/bin/go" test -count=1 -v ledger.go ledger_test.go pin_test.go) >studies/5303/out/native-fixture.txt 2>&1
rc=$?;echo "$rc" >studies/5303/out/native-fixture.exit
if [[ "$rc" != 0 ]];then exit "$rc";fi
(cd "$d";"$tool/bin/go" test -race -count=1 -v ledger.go ledger_test.go pin_test.go) >studies/5303/out/native-fixture-race.txt 2>&1
rc=$?;echo "$rc" >studies/5303/out/native-fixture-race.exit;exit "$rc"
