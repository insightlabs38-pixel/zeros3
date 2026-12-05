#!/bin/bash
set -euo pipefail
mkdir -p patches scratch
for m in sample8 sample8fast relative; do
 (diff -u --label a/zeros3.go --label b/zeros3.go native/stock/zeros3.go "native/$m/zeros3.go" >"patches/$m.patch" || [[ $? == 1 ]])
 cp native/stock/zeros3.go scratch/
 (
 cd scratch
 git apply --check "../patches/$m.patch"
 git apply "../patches/$m.patch"
 cmp zeros3.go "../native/$m/zeros3.go"
 sha256sum zeros3.go
 )
 sha256sum "patches/$m.patch"
done
