#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/zn7incidence573-study";D=/tmp/zs-zn7incidence573-src;B=/tmp/zs-zn7incidence573.test
echo "unit=573 build_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then for corpus in smol qwen;do if [ "$corpus" = smol ];then data=/tmp/zs289-corpus;else data=/tmp/zs-qwen572;fi
 (cd "$D";GOGC=90 ZEROS3_BACKLOG_556_ROOT="$data" "$B" -test.run '^TestBacklogZN7Incidence573$' -test.v -test.timeout=20m)> "$P/$corpus.txt" 2>&1;r=$?;echo "$r">"$P/$corpus.exit";if [ "$r" != 0 ];then break;fi
done;fi
echo "unit=573 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") smol=$(cat "$P/smol.exit" 2>/dev/null) qwen=$(cat "$P/qwen.exit" 2>/dev/null)"
