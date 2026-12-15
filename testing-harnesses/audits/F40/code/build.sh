#!/bin/bash
# build.sh ENGINE_TREE OUTBIN [native]: F40 lab binary = clean engine tree + lab hook + zeros3_f40lab_test.go
# (-tags f40lab). With "native": the tree gets the candidate f40-lifetime-classes.patch plus
# f40-native-lab-hook.patch (lab hook + lab clock) and zeros3_f40native_test.go (-tags f40lab,f40native).
# The tree must be clean at the pin; it is restored afterwards.
set -e
T=$1; OUT=$2; MODE=${3:-}; D=$(cd "$(dirname "$0")" && pwd)
cd "$T"
git diff --quiet zeros3.go || { echo "tree not clean" >&2; exit 1; }
restore() { git checkout -q zeros3.go; rm -f zeros3_f40lab_test.go zeros3_f40native_test.go; }
trap restore EXIT
tags=f40lab
if [ "$MODE" = native ]; then
  git apply "$D/f40-lifetime-classes.patch"; patch -s -p1 < "$D/f40-native-lab-hook.patch"
  cp "$D/zeros3_f40native_test.go"$(test -f "$D/zeros3_f40native_test.go" || echo .txt) zeros3_f40native_test.go; tags=f40lab,f40native
else
  git apply "$D/f40-lab-hook.patch"
fi
cp "$D/zeros3_f40lab_test.go"$(test -f "$D/zeros3_f40lab_test.go" || echo .txt) zeros3_f40lab_test.go
go test -tags "$tags" -c -o "$OUT" .
echo built "$OUT"
