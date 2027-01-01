#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5051/out/fallback-only
mkdir -p "$out"
test "$(cat studies/5051/out/qualification.exit)" = 0
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
# Don't duplicate if the active qualification happened to include the fallback.
if grep -q '^--- PASS: TestPositionRunsNativeFallback5051 ' studies/5051/out/panel.txt && grep -q '^--- PASS: TestPositionRunsNativeFallback5051 ' studies/5051/out/race.txt;then echo 0 > "$out/qualification.exit";exit 0;fi
test "$(git hash-object owner243/zeros3.go)" = 6f5741f0d18cad7c1c7cc4a8ace186d51525c23b
sha256sum -c studies/5051/out/inputs-preflight.sha256
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
w=$(mktemp -d "$TMPDIR/fallback5051.XXXXXX");trap 'rm -rf -- "$w"' EXIT
cp owner243/zeros3.go "$w/"
(cd "$w";patch --fuzz=0 -p1 < "$r/studies/5051/out/candidate.patch") > "$out/apply.txt"
test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/5051/out/final-engine.txt)"
cp producer_guard239_selected_test.go "$w/producer_guard_test.go";cp owner_helpers1467_test.go "$w/owner_helpers_test.go"
cp studies/5051/{regression_test.go,stock_oracle_test.go,large_holdout_test.go} "$w/"
for stage in normal race;do
 if test -f "$out/$stage.exit";then test "$(cat "$out/$stage.exit")" = 0;continue;fi
 args=();if [[ "$stage" == race ]];then args=(-race);fi
 set +e
 (cd "$w";go test "${args[@]}" -v -timeout 15m -run '^TestPositionRunsNativeFallback5051$' *.go) > "$out/$stage.txt" 2>&1
 rc=$?;set -e
 if test "$rc" = 0 && ! grep -q '^--- PASS: TestPositionRunsNativeFallback5051 ' "$out/$stage.txt";then rc=125;fi
 echo "$rc" > "$out/$stage.exit";test "$rc" = 0
done
echo 0 > "$out/qualification.exit"
