#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_BACKLOG_ROOT4996="$r" ZS_DSSE4996_OUT="$r/fixtures/native-dsse4996"
mkdir -p "$GOCACHE" "$TMPDIR" "$ZS_DSSE4996_OUT"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/4996/out
src="$base/zs-df244-planning-inputs/repo/zeros3.go"
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
test "$(git hash-object "$src")" = 3f1561c4500a972652d94a89d621b5d12eca2a33
test "$(git hash-object producer_guard239_selected_test.go)" = d7693aad14f57af3974aae0b13b272167160c2c3
sha256sum -c "$out/inputs-preflight.sha256"
if ! test -f /tmp/zeros3-bgzf-reference4972;then go build -o /tmp/zeros3-bgzf-reference4972 studies/4972/main.go;fi
sha256sum -c studies/4984/out/inputs.sha256
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
mkdir -p "$out/native"
if ! test -f "$out/native/qualification.exit";then
 bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$src" 3f1561c4500a972652d94a89d621b5d12eca2a33 studies/4996 '^TestExperimentDetachedAttestation4996$' producer_guard239_selected_test.go owner_helpers1467_test.go "$out/native"
fi
test "$(cat "$out/native/qualification.exit")" = 0
# Retain exact test-public fixture bytes; no actual operator credentials.
if ! python studies/4996/external.py "$ZS_DSSE4996_OUT" >"$out/external-native.json" 2>"$out/external-native-error.txt";then
 w=$(mktemp -d "$TMPDIR/dsse4996.XXXXXX");trap 'rm -rf -- "$w"' EXIT
 cp "$src" "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 < "$r/$out/native/candidate.patch")
 test "$(git hash-object "$w/zeros3.go")" = "$(cat "$out/native/final-engine.txt")"
 cp studies/4996/regression_test.go "$w/"
 (cd "$w";go test -v -run '^TestExperimentDetachedAttestation4996$' zeros3.go regression_test.go)> "$out/external-resume.txt"
 python studies/4996/external.py "$ZS_DSSE4996_OUT" >"$out/external-native.json" 2>"$out/external-native-error.txt"
fi
echo 0 > "$out/external-native.exit"
for f in "$out/native"/*;do test "$(basename "$f")" = qualification.exit || cp "$f" "$out/";done
echo 0 > "$out/qualification.exit"
