#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f lr914/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat lr912/run.exit)" = 0
test "$(git hash-object ma3335/upstream/zeros3.go)" = cb73ae26516bdb211defa9fbf6a6aaee7f7b907b
mkdir -p lr914/{raw,testtmp}
export GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2800MiB TMPDIR="$r/lr914/testtmp" LR907_IMG="$r/lr912/inputs"
if [[ ! -x lr912/tmp/test-stock || ! -x lr912/tmp/test-direct ]];then
    mkdir -p lr912/{stock,direct,tmp}
    python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .40
    work="$(mktemp -d /tmp/zeros3-cpu-build.XXXXXX)";trap 'rm -rf -- "$work"' EXIT
    export GOTMPDIR="$work" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOFLAGS="-p=1 -buildvcs=false"
    python3 lr912/stage.go.py
    for variant in stock direct;do
        for f in "$r"/ma3335/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" "lr912/$variant/";done
        python3 lr908/generate.py ma3335/upstream/zeros3.go "lr912/$variant/zeros3.go" "$variant"
        (cd "lr912/$variant";gofmt -w zeros3.go audit_rotated_gate_test.go;go test -c -o "../tmp/test-$variant")
    done
fi
python3 lr904/verify.py
bash ma3349/fetch.sh
python3 lr912/inputs.py
export AUDIT_INPUT_KEY="$(sha256sum lr912/tmp/test-* lr912/raw/input.json lr914/run.sh);$GOMAXPROCS;$GOGC"
for shape in ext4.raw squashfs.raw sqlite-sparse.raw ext4.gz;do
    pattern="${shape//./[.]}"
    for pair in 0 1 2 3;do
        arms="stock direct";if (( pair%2 ));then arms="direct stock";fi
        for variant in $arms;do
            mode=0;if [[ "$variant" == direct ]];then mode=1;fi
            label="$shape-$pair-$variant"
            run_phase "$label" "lr914/raw/$label.log" bash -c '
                TIMEFORMAT="LR914 usage real=%3R user=%3U sys=%3S"
                export LR912_DIRECT="$1"; shift
                time "$@"
            ' bash "$mode" "lr912/tmp/test-$variant" -test.short -test.v -test.run "^TestLR912RotatedCDC$/^${pattern}$" -test.count=1 -test.timeout=150s
            test "$(grep -c 'LR912 exact' "lr914/raw/$label.log")" = 1
            test "$(grep -c 'LR914 usage' "lr914/raw/$label.log")" = 1
        done
    done
done
python3 lr914/stats.py >lr914/raw/summary.log
printf '0\n' >lr914/run.exit
