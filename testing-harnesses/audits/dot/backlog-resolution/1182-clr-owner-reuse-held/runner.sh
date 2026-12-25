#!/bin/bash
W="$1";G="$2";Q="$W/clrowners1182-native";D="$W/fixture-tmp-1182/src";B="$W/fixture-tmp-1182/testbin"
export GOTMPDIR="$W/fixture-tmp-1182/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1182_ROOT="$W/clr112-corpus"
mkdir -p /tmp/zs-runtime1182
cp "$D/zeros3.go" "$W/fixture-tmp-1182/candidate.go.tmp"
for arm in candidate stock;do
 if [ "$arm" = stock ];then cp /tmp/zs-base179/zeros3.go "$D/zeros3.go";fi
 find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
 git hash-object "$D/zeros3.go">"$Q/$arm-engine.txt"
 (cd "$D";go test -c -o "$B" *.go)> "$Q/$arm-build.txt" 2>&1;r=$?;echo "$r">"$Q/$arm-build.exit";test "$r" = 0 || break
 find /tmp/zs135-gocache -type f -name '*-d' -size +1M -delete
 (cd "$D";GOTMPDIR=/tmp/zs-runtime1182 TMPDIR=/tmp/zs-runtime1182 GOGC=90 "$B" -test.run '^TestBacklogCLROwners1182$' -test.v -test.timeout=20m)> "$Q/$arm-panel.txt" 2>&1;r=$?;echo "$r">"$Q/$arm-panel.exit";rm -f "$B";test "$r" = 0 || break
done
mv "$W/fixture-tmp-1182/candidate.go.tmp" "$D/zeros3.go"
exit "$r"
