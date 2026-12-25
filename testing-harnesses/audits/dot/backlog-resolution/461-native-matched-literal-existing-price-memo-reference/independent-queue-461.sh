#!/bin/bash
W="$1"; export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
deadline=$((SECONDS+7200))
while ! grep -q '^unit=460 terminal=' "$W/independent-queue-460.txt"; do
 if [ "$SECONDS" -ge "$deadline" ]; then echo "predecessor terminal receipt unavailable"; exit 75; fi
 sleep 3
done
for spec in '461 litprefix TestBacklogLitPrefix461(Exact|Actual)'; do
 read -r n name test <<< "$spec"; P="$W/$name$n-study"; D="/tmp/zs-$name$n-src"; stem="/tmp/zs-$name$n-final.test"
 echo "unit=$n build_start=$(date -u +%FT%TZ)"
 (cd "$D"; go test -c -o "$stem" *.go) >"$P/build.txt" 2>&1; r=$?; echo "$r">"$P/build.exit"
 if [ "$r" = 0 ]; then
  (cd "$D"; GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" ZEROS3_SQLITE445_CORPUS=/tmp/zs-sqlite445-corpus "$stem" -test.run "^$test$" -test.v -test.timeout=18m) >"$P/panel.txt" 2>&1; echo $? >"$P/panel.exit"
 fi
 echo "unit=$n terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
done
