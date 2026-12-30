#!/usr/bin/env bash
# Separate reference panels on exactly the same unmodified DF235 owner.
set -euo pipefail
cd /tmp/zs-resume
root=$PWD
base=/workspace/scratch/59970b1bf780
owner=/tmp/zs-base235/zeros3.go
expected=1baf52aba7b0f17a40d9b176629462465becff13
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35
exec 9>/tmp/native-stage-0329.lock;flock 9
ids=();for id in 4240 4245 4256; do [[ -f studies/$id/out/qualification.exit ]] || ids+=("$id");done
(("${#ids[@]}")) || exit 0
[[ "$(git hash-object "$owner")" == "$expected" ]]
w=$(mktemp -d "$TMPDIR/shared-reference.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/src" "$w/run"
export GOTMPDIR="$w/run"
if [[ " ${ids[*]} " == *" 4240 "* || " ${ids[*]} " == *" 4245 "* ]];then
  export ZS4215_INPUT="$base/zs-las4215" ZS4239_INPUT="$w/producer"
  python studies/4215/acquire.py "$ZS4215_INPUT" > "$w/source.sha256";cmp studies/4215/out/source.sha256 "$w/source.sha256"
  if ! PYTHONPATH="$ZS4215_INPUT/vendor:$base/zs-array2093-vendor" python -c 'import laspy,lazrs;assert laspy.__version__=="2.7.0"'; then bash studies/4215/acquire-wheels.sh; fi
  export PYTHONPATH="$ZS4215_INPUT/vendor:$base/zs-array2093-vendor"
  python studies/4239/producer.py "$ZS4215_INPUT" "$ZS4239_INPUT" > "$w/producer.json";cmp studies/4239/out/result.json "$w/producer.json"
fi
if [[ " ${ids[*]} " == *" 4245 "* ]];then
  export ZS4243_INPUT="$w/composed"
  python studies/4243/reference.py "$ZS4239_INPUT" "$ZS4243_INPUT" > "$w/composed.json";cmp studies/4243/out/result.json "$w/composed.json"
fi
if [[ " ${ids[*]} " == *" 4256 "* ]];then
  export ZS4252_INPUT="$base/zs-fits4252"
  PYTHONPATH="$base/zs-array2093-vendor" bash studies/4252/acquire.sh "$ZS4252_INPUT" > "$w/tess.sha256";cmp studies/4252/out/source.sha256 "$w/tess.sha256"
  PYTHONPATH="$base/zs-array2093-vendor" python studies/4252/reference.py "$ZS4252_INPUT" > "$w/tess.json";cmp studies/4252/out/result.json "$w/tess.json"
fi
cp "$owner" "$w/src/zeros3.go";cp owner_helpers1467_test.go "$w/src/owner_helpers_test.go"
for id in "${ids[@]}";do cp studies/$id/regression_test.go "$w/src/ref_${id}_test.go";done
cd "$w/src"
sha256sum *.go > "$w/shared-inputs.sha256"
status=0
go test -c -o "$w/test" *.go > "$w/build.txt" 2>&1 || status=$?
cd "$root"
if [[ "$status" != 0 ]];then
  cp "$w/build.txt" recovery-support/shared-reference-build-failure-4240-4245-4256.txt
  cp "$w/shared-inputs.sha256" recovery-support/shared-reference-build-failure-4240-4245-4256.sha256
  flock -u 9
  for id in "${ids[@]}";do
    case "$id" in
      4240) bash recovery-support/run-4240-native-laz-history-reference.sh || true;;
      4245) bash recovery-support/run-4245-native-laz-root-reference.sh || true;;
      4256) bash recovery-support/run-4256-native-fits-column-store-reference.sh || true;;
    esac
  done
  exit 0
fi
any=0
for id in "${ids[@]}";do
  out="$root/studies/$id/out"
  case "$id" in
    4240) name=TestBacklogNativeLAZHistoryCuts4240;;
    4245) name=TestBacklogNativeLAZRootComposition4245;;
    4256) name=TestBacklogNativeFITSTESSColumnStore4256;;
  esac
  go version > "$out/go-version.txt"
  sha256sum "$owner" owner_helpers1467_test.go "studies/$id/regression_test.go" > "$out/inputs.sha256"
  cp "$w/shared-inputs.sha256" "$out/shared-build-inputs.sha256";cp "$w/build.txt" "$out/build.txt"
  echo 0 > "$out/build.exit"
  status=0
  GOGC=90 "$w/test" -test.run "^$name$" -test.v -test.timeout=15m > "$out/panel.txt" 2>&1 || status=$?
  if [[ "$status" == 0 ]] && ! grep -q "^--- PASS: $name " "$out/panel.txt";then status=125;fi
  echo "$status" > "$out/panel.exit"
  cmp "$owner" "$w/src/zeros3.go"
  echo "$status" > "$out/qualification.exit"
  if [[ "$status" != 0 ]];then any=$status;fi
done
exit "$any"
