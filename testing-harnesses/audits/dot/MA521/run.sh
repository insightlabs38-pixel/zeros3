#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}
o="$d/ma521"
exec 9>"$d/.small-native-compiler.lock";flock 9
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$d/ma511/extent/." "$o/native/"
cp "$o/code/ma521_recipe_projection_test.go" "$o/native/"
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data"
cd "$o/native"
sha256sum -c "$d/ma511/raw/source.sha256"
"$d/toolchain/go/bin/go" test -run '^TestMA521RecipeProjection$' -count=1 -v >"$o/raw/projection.log" 2>&1
