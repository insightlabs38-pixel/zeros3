#!/usr/bin/env bash
set -euo pipefail
go=$1
shift
mkdir -p raw
python3 oracle.py
for arm in "$@";do
 case "$arm" in
 stock) flags=stock;;
 digest) flags=digest;;
 digestwriter) flags=digestwriter;;
 stat) flags=statio;;
 bounds) flags=boundio;;
 scanbuf) flags=scanbuf;;
 scanonce) flags=scanonce;;
 right) flags=right;;
 rightcap) flags=rightcap;;
 all) flags=digest,boundio,scanbuf,scanonce;;
 esac
 mkdir -p "$arm"
 python3 variants.py base.go.txt "$arm/zeros3.go" "$flags"
 cp ma26_test.go oracle_test.go "$arm/"
 "$(dirname "$go")/gofmt" -w "$arm"/*.go
 (cd "$arm";GOMAXPROCS=4 "$go" test -c -o "../$arm.test" zeros3.go ma26_test.go oracle_test.go) >"raw/$arm.build.log" 2>&1
done
