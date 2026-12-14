#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3278/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3259/run.exit)" = 0
test "$(cat ma3273/run.exit)" = 0
test "$(cat ma3268/run.exit)" = 0
test "$(cat ma3238/run.exit)" = 0
test "$(git hash-object ma3268/src/zeros3.go)" = "$(cat ma3268/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2350000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3278/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3278/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3278/src/$n";done
test ! -L ma3278/src/zeros3.go
python3 ma3278/generate.py ma3268/src/zeros3.go ma3278/src/zeros3.go
cp ma3262/src/audit_reach_inputs_test.go ma3278/src/audit_reach_inputs_test.go
sed 's/MA3267/MA3278/g;s/ma3267Sink/ma3278Sink/g;s/ma3267PartRoots/ma3278Detach/g' ma3267/ma3267_test.go >ma3278/src/audit_capture_density_test.go
cp ma3238/ma3238_test.go ma3278/src/audit_shared_root_lifecycle_test.go
python3 - <<'GENERATE_TESTS'
from pathlib import Path
s=Path("ma3247/ma3247_test.go").read_text()
a=s.index("func TestMA3247")
b=s.index("func BenchmarkMA3247",a)
s='package main\n\nimport "fmt"\nimport "reflect"\nimport "sort"\nimport "strings"\nimport "testing"\n\n'+s[a:b]
s=s.replace("MA3247","MA3278").replace("ma3247Scratch","ma3278Detach")
s=s.replace("\tma3240Fast.Store(true)\n\tdefer ma3240Fast.Store(false)\n","")
Path("ma3278/src/audit_capture_sort_test.go").write_text(s)
GENERATE_TESTS

python3 - <<'GENERATE_OBSERVER'
from pathlib import Path
s=Path("ma3268/ma3268_test.go").read_text()
key="func TestMA3268CleanObservedRun(t *testing.T) {"
assert s.count(key)==1
s=s.replace(key,key+"\n\tma3278Detach.Store(true)\n\tdefer ma3278Detach.Store(false)")
Path("ma3278/src/audit_capture_observed_test.go").write_text(s)
GENERATE_OBSERVER
cd ma3278/src
gofmt -w zeros3.go audit_*test.go
git hash-object zeros3.go >../raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -v -run '^(TestMA3278RootCaptureKeepsAllVisibleSessions|TestMA3278PartSortExact|TestMA3268CleanObservedRun|TestMA3238ActualLooseExpiryReclaim)$' -count=1 -timeout=250s
run_phase bench ../raw/bench.log go test -run '^$' -bench '^BenchmarkMA3278' -benchmem -count=3 -benchtime=60ms -timeout=240s
run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA3278RootCaptureKeepsAllVisibleSessions|TestMA3278PartSortExact|TestMA3268CleanObservedRun|TestMA3238ActualLooseExpiryReclaim)$' -count=1 -timeout=260s
for p in focus race;do
 test "$(grep -c 'MA3278 exact rosters=' "../raw/$p.log")" = 4
 grep -q 'MA3268 exact six observed roots' "../raw/$p.log"
 grep -q 'MA3278 exact current' "../raw/$p.log"
 grep -q 'MA3238 exact physical-before' "../raw/$p.log"
done
printf '0\n' >../run.exit
