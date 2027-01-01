#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
tool=/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go
export ZS_GO_ROOT="$tool" GOCACHE=/tmp/zs-dec31-gocache GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
mkdir -p out
if [[ "$#" == 1 ]];then
 d=$(mktemp -d);trap 'rm -rf -- "$d"' EXIT
 python - "$1" "$d" <<'PY'
import zipfile,sys, pathlib
p=pathlib.Path(sys.argv[2])
with zipfile.ZipFile(sys.argv[1]) as z:
 for n in z.namelist():
  q=p/n
  if not q.resolve().is_relative_to(p.resolve()):raise ValueError(n)
  q.parent.mkdir(parents=True,exist_ok=True);q.write_bytes(z.read(n))
PY
 export ZS_LEASE_FIXTURE="$d";out=out/native-fixture
else
 unset ZS_LEASE_FIXTURE;out=out/source-reference
fi
set +e
"$tool/bin/go" test -count=1 -v ledger.go ledger_test.go >"$out.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out.exit";exit "$rc"
