#!/bin/bash
# gocache.sh PIN NEW PORT MODULE V1 V2: `go vet ./...` of two versions through `gocache run` into one store, then `repack -apply` of copies by both binaries (KB of packs), deep verification.
: ${S:?}; export AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01 AWS_REGION=us-east-1
pin=$1 new=$2 p=$3 mod=$4; shift 4; W=$(mktemp -d $S/gc-XXXX); set -e; trap 'kill $pid 2>/dev/null; rm -rf $W' EXIT
$pin serve -store $W/s -addr 127.0.0.1:$p > $W/log 2>&1 & pid=$!; sleep .5
id=$($pin gocache create -endpoint http://127.0.0.1:$p | grep -oE "[0-9a-f]{8}-[0-9a-f-]{27}" | head -1)
for v in "$@"; do d=$(go mod download -json $mod@$v | python3 -c 'import json,sys; print(json.load(sys.stdin)["Dir"])'); cp -r $d $W/$v; chmod -R u+w $W/$v
 (cd $W/$v && GOFLAGS=-mod=mod GOCACHE=$W/c-$v GOCACHEPROG="$pin gocache run -endpoint http://127.0.0.1:$p -tree $id -job vet" go vet ./... > $W/vet-$v.log 2>&1 || tail -2 $W/vet-$v.log); done
kill $pid; wait $pid || true
kb() { du -s --block-size=1000 $1/packs | cut -f1; }; line="$mod arrived $(kb $W/s)"
for a in pin new; do cp -r $W/s $W/$a; ${!a} repack -store $W/$a -apply > /dev/null; $pin verify -deep -store $W/$a > $W/v 2>&1 || { tail $W/v; exit 1; }; line="$line | $a $(kb $W/$a)"; done; echo "$line"
