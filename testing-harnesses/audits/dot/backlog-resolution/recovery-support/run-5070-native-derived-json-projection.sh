#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5070="$r" ZS_DERIVE5070=/tmp/zs-derive5070
mkdir -p "$GOCACHE" "$TMPDIR" "$ZS_DERIVE5070"
# Parent must complete qualification and exact external verification before we
# enter the native lock. Do not hold the lock while waiting for a queued parent.
for x in studies/5064/out/qualification.exit studies/5064/out/external.exit;do test -f "$x" && test "$(cat "$x")" = 0 || exit 75;done
out=studies/5070/out
test "$(cat studies/5064/out/final-engine.txt)" = "$(cat "$out/parent-provisional.txt")"
exec 9>/tmp/native-stage-0329.lock;flock 9
test "$(git hash-object owner243/zeros3.go)" = 6f5741f0d18cad7c1c7cc4a8ace186d51525c23b
mkdir -p replay5064
if ! test -f replay5064/zeros3.go;then cp owner243/zeros3.go replay5064/zeros3.go;(cd replay5064;patch --fuzz=0 -p1 < ../studies/5064/out/candidate.patch);fi
test "$(git hash-object replay5064/zeros3.go)" = "$(cat "$out/parent-provisional.txt")"
test "$(git hash-object studies/5070/native.patch)" = "$(cat "$out/patch-blob.txt")"
sha256sum -c "$out/inputs-preflight.sha256"
if ! test -f "$out/qualification.exit";then
 if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
 bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh replay5064/zeros3.go "$(cat "$out/parent-provisional.txt")" studies/5070 '^TestDeriveJSON(Projection|Version)5070$' producer_guard239_selected_test.go owner_helpers1467_test.go "$out"
fi
test "$(cat "$out/qualification.exit")" = 0
if ! test -f "$out/external.exit";then
 set +e;python studies/5070/verify.py "$r" "$ZS_DERIVE5070" >"$out/external.txt" 2>"$out/external-error.txt";rc=$?;echo "$rc" >"$out/external.exit";exit "$rc"
fi
exit "$(cat "$out/external.exit")"
