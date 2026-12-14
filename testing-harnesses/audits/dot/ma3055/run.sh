#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$r")"
exec 9>native-stage-0329.lock; flock -w 3600 9
test ! -f ma3055/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3055/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
bash ma3044/upstream-overlay.sh
test "$(git hash-object ma3044/upstream/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" "ma3055/src/${f##*/}";done
for stage in ma2884 ma2967 ma3044;do
 while read -r h f; do
  if [[ "$f" != zeros3_df92_test.go && "$f" != zeros3.go ]]; then ln -sfn "$r/$stage/upstream/$f" "ma3055/src/$f"; fi
 done <"$stage/upstream-root.git-blobs"
done
if [[ -L ma3055/src/zeros3.go ]];then unlink ma3055/src/zeros3.go;fi
cp ma3044/upstream/zeros3.go ma3055/src/zeros3.go
src=ma2967/upstream/zeros3_df92_test.go
test ! -L ma3055/src/zeros3_df92_test.go

python3 ma3045/apply.py "$src" ma3055/tmp/ready.go ma3055/tmp/unused-comparison.go
python3 ma3055/apply.py ma3055/tmp/ready.go ma3055/tmp/patched.go
python3 - "$src" ma3055/tmp/patched.go ma3055/src/zeros3_df92_test.go <<'PYFIX'
from pathlib import Path
import sys
base,fixed,out=map(Path,sys.argv[1:])
def bounds(s):
 a=s.index("func TestDF92LooseInventoryConcurrentPublish(")
 return a,s.index("// Empty shard directories",a)
a,b=base.read_text(),fixed.read_text()
i,j=bounds(a);k,l=bounds(b)
copy=b[k:l].replace("TestDF92LooseInventoryConcurrentPublish(","TestMA3045Fixed(",1)
out.write_text(a[:j]+copy+a[j:])
PYFIX
gofmt -w ma3055/tmp/patched.go ma3055/src/zeros3_df92_test.go
(diff -u --label a/zeros3_df92_test.go --label b/zeros3_df92_test.go "$src" ma3055/tmp/patched.go || [[ $? == 1 ]]) >ma3055/bounded-concurrent-inventory-test.patch
cp "$src" "$tmp/zeros3_df92_test.go"
patch --fuzz=0 --batch "$tmp/zeros3_df92_test.go" <ma3055/bounded-concurrent-inventory-test.patch >ma3055/raw/reapply.log
cmp "$tmp/zeros3_df92_test.go" ma3055/tmp/patched.go
cd ma3055/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df92_test.go ../../ma3045/stress-bounded.py);$GOMAXPROCS"
run_phase build ../raw/build.log go test -c -o "../tmp/compare"
cpus="$(python3 -c 'import os;print(",".join(map(str,sorted(os.sched_getaffinity(0))[:2])))')"
run_phase bounded ../raw/bounded.json taskset -c "$cpus" python3 ../../ma3045/stress-bounded.py ../tmp/compare ../raw/progress.jsonl --procs 4 --count 8 --timeout 95
run_phase focus ../raw/focus.log ../tmp/compare -test.v -test.run '^TestMA3045Fixed$' -test.count=12 -test.timeout=160s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3045Fixed$' -count=12 -timeout=420s
test "$(grep -c '^--- PASS: TestMA3045Fixed ' ../raw/focus.log)" = 12
test "$(grep -c '^--- PASS: TestMA3045Fixed ' ../raw/race.log)" = 12
printf '0\n' >../run.exit
