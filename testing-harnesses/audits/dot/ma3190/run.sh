#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3190/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(git hash-object ma3187/src/zeros3.go)" = 5e2ae178d34615649e510ea66c05d0c7a8238a3d
test "$(cat ma3187/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2750000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3190/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3190/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3190/src/$n";done
ln -sfn "$r/ma3187/src/testdata" ma3190/src/
test ! -L ma3190/src/zeros3.go
python3 ma3190/generate.py ma3187/src/zeros3.go ma3190/src/zeros3.go
python3 ma3190/generate-test.py ma3188/native_test.go ma3190/src/audit_snapshot_heap_test.go
cat >ma3190/src/audit_decoder_controls_test.go <<'GOTEST'
package main
import "testing"
func TestMA3190TreatedMetadataControls(t *testing.T){
 const mode=3
 ma3190Mode.Store(mode)
 defer ma3190Mode.Store(0)
 t.Run("page-archive",TestFB09MetadataPagesMatchCheckpoint)
 t.Run("canonical-bounds",TestFB09MetadataPageCanonicalOrderAndLimit)
 t.Run("portable",TestFB11SnapshotPagesAndPortableCompatibility)
}
GOTEST
sha256sum -c lr868/archive-inputs.sha256
export MA3188_ROOT="$r"
cd ma3190/src
gofmt -w zeros3.go audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go ../../lr868/archive-inputs.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA3190TreatedMetadataControls$' -count=1 -timeout=220s
run_phase race ../raw/race.log env MA3190_ARCHIVE=lr803/fixture/libarchive-3.8.9.tar.gz MA3188_ARM=3 go test -race -short -v -run '^TestMA3190(TreatedMetadataControls|MetadataPageDecode)$' -count=1 -timeout=260s
run_phase build ../raw/build.log go test -c -o ../tmp/heap.test
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/heap.test);650MiB"
archives=(lr735/fixture/cmake-4.3.6.tar.gz lr735/fixture/curl-8.24.0.tar.gz lr803/fixture/libarchive-3.8.9.tar.gz)
for round in 1 2;do
 for corpus in 0 1 2;do
  order=(0 1 3 2); if [[ $(( (round+corpus)%2 )) == 0 ]];then order=(2 3 1 0);fi
  for arm in "${order[@]}";do
    label="$round-$corpus-$arm"
    run_phase "$label" "../raw/$label.log" env GOMEMLIMIT=650MiB MA3190_ARCHIVE="${archives[$corpus]}" MA3188_ARM="$arm" ../tmp/heap.test -test.short -test.v -test.run '^TestMA3190MetadataPageDecode$' -test.timeout=280s
  done
 done
done
grep -h MA3190_RESULT ../raw/[12]-[012]-[0123].log >../raw/measurements.txt
test "$(wc -l <../raw/measurements.txt)" = 24
printf '0\n' >../run.exit
