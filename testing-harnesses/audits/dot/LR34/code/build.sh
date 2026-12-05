#!/bin/bash
set -euo pipefail
mkdir -p tmp raw variants
for m in baseline capint saturate project;do
 mkdir -p "variants/$m"
 cp base/go.mod code/ownership_test.go "variants/$m/"
 python3 code/variants.py base/zeros3.go "variants/$m/zeros3.go" "$m"
 python3 code/adapter.py "variants/$m/adapter_test.go" "$m"
 if [ "$m" = project ];then cp code/project_test.go "variants/$m/";fi
 (cd "variants/$m";gofmt -w zeros3.go adapter_test.go;go test -c -o "../../tmp/$m.test")
 "tmp/$m.test" -test.v -test.run '^TestLR34' >"raw/exact-$m.txt" 2>&1
 if [ "$m" != baseline ];then diff -u <(grep -o 'LR34OWN .*' raw/exact-baseline.txt) <(grep -o 'LR34OWN .*' "raw/exact-$m.txt");fi
done
