#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1");shift
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
here=$PWD
export TMPDIR="$here/tmp" GOMAXPROCS=2
for m in "$@";do
 dir="tmp/root-$m";mkdir -p "$dir"
 git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '^zeros3.*_test.go$') | tar -xf - -C "$dir"
 cp base/zeros3.go "$dir/"
 if [[ $m != stock ]];then (cd "$dir";git apply --check "$here/patches/$m.patch";git apply "$here/patches/$m.patch");fi
 cp code/native_test.go "$dir/ma66_native_test.go"
 python3 code/instrument.py "$dir/zeros3.go"
 gofmt -w "$dir/zeros3.go"
 if ! ( cd "$dir"; taskset -c "${MA66_BUILD_CPU:-3,4}" go test -p=2 -c -o "../native-$m.test" . ) >"raw/build-native-$m.txt" 2>&1;then
   cat "raw/build-native-$m.txt";exit 1
 fi
done
