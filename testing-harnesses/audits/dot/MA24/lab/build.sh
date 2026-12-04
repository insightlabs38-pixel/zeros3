#!/usr/bin/env bash
set -euo pipefail
go=$1
shift
mkdir -p logs
for arm in "$@";do
 case "$arm" in
 stock) flags=stock;;
 hash) flags=hash;;
 single) flags=single;;
 skip) flags=skip;;
 sparse) flags=sparse;;
 other) flags=prefix,dry,repair;;
 ordered) flags=orderedfold;;
 combined) flags=hash,single,prefix,drygen,repair,sparse,orderedfold;;
 selected) flags=hash,single,prefix,dry,repair,sparse;;
 esac
 mkdir -p "$arm"
 python3 variants.py base.go.txt "$arm/zeros3.go" "$flags"
 python3 oracle.py base.go.txt "$arm/zeros3.go" "$arm/ma24_oracle_test.go"
 cp ma24_test.go "$arm/"
 "$(dirname "$go")/gofmt" -w "$arm"/*.go
 (cd "$arm"; GOMAXPROCS=4 "$go" test -c -o "../$arm.test" zeros3.go ma24_test.go ma24_oracle_test.go) >"logs/$arm-build.log" 2>&1
done
