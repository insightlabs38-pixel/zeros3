#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f lr908/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat lr907/run.exit)" = 0
owner=ma3306/upstream/zeros3.go
test "$(git hash-object "$owner")" = be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9
mkdir -p lr908/{raw,tmp,testtmp,stock,direct}
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2150000000 --age-hours .40
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr908/testtmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2800MiB GOFLAGS="-p=1 -buildvcs=false"
export LR907_IMG="$r/lr904/tmp"
python3 lr904/verify.py
python3 - <<'PY'
from pathlib import Path
p=Path("lr907/cold_test.go")
s=p.read_text().replace("TestLR907FreshSignedStore","TestLR908DirectControl").replace("LR907 exact","LR908 exact")
a=s.index("            rounds:=3")
b=s.index("                    t.Run(fmt.Sprintf",a)
s=s[:a]+'''            mode:=int64(0)
            if os.Getenv("LR908_DIRECT")=="1"{mode=4}
            for round:=range 1{
                for arm,mode:=range []int64{mode}{
'''+s[b:]
for name in ("stock","direct"):
    Path("lr908",name,"audit_direct_gate_test.go").write_text(s)
PY
for variant in stock direct;do
 for f in "$r"/ma3306/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" "lr908/$variant/";done
 python3 lr908/generate.py "$owner" "lr908/$variant/zeros3.go" "$variant"
 (
  cd "lr908/$variant"
  gofmt -w zeros3.go audit_direct_gate_test.go
  export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_direct_gate_test.go ../run.sh);$GOMAXPROCS"
  if [[ ! -x ../tmp/test-$variant ]]; then rm -f "../raw/build-$variant.log.build-$variant.sha256";fi
  run_phase "build-$variant" "../raw/build-$variant.log" go test -c -o "../tmp/test-$variant"
 )
done
cd lr908
export AUDIT_INPUT_KEY="$(go version);$(sha256sum tmp/test-* ../lr904/raw/input-receipt.jsonl);$GOMAXPROCS"
for i in 0 1 2;do
 for arm in a b c;do
    variant=stock;mode=0
    if [[ "$arm" == b ]];then variant=direct;mode=1;fi
    run_phase "pair-$i-$arm" "raw/$i-$arm.log" env LR908_DIRECT="$mode" "tmp/test-$variant" -test.short -test.v -test.run '^TestLR908DirectControl$' -test.count=1 -test.timeout=180s
    test "$(grep -c 'LR908 exact' "raw/$i-$arm.log")" = 4
 done
done
cd direct
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_direct_gate_test.go ../../lr904/raw/input-receipt.jsonl);$GOMAXPROCS"
run_phase race ../raw/race.log env LR908_DIRECT=1 go test -short -race -v -run '^TestLR908DirectControl$' -count=1 -timeout=220s
test "$(grep -c 'LR908 exact' ../raw/race.log)" = 4
printf '0\n' >../run.exit
