#!/bin/bash
W="$1";G="$2";P="$W/datasetgroup1034-study";D=/tmp/zs-datasetgroup1034-qual;B="$W/fixture-tmp-1034/qual.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1034_ROOT="$W"
build(){ find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
(cd "$D";go test -c "$@" -o "$B" *.go)>"$P/$ST-build.txt" 2>&1;r=$?;echo "$r">"$P/$ST-build.exit";test "$r" = 0 || exit "$r";}
ST=identity-update;build
(cd "$D";TMPDIR="$W/fixture-tmp-1034" GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=20m)>"$P/$ST.txt" 2>&1;r=$?;echo "$r">"$P/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B"
ST=qual;build
(cd "$D";TMPDIR="$W/fixture-tmp-1034" GOGC=90 "$B" -test.run '^(TestDF45ProducerIdentity|TestDF172ComposeCuts|TestBacklogDatasetGroup1034Integration)$' -test.v -test.timeout=20m)>"$P/$ST.txt" 2>&1;r=$?;echo "$r">"$P/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B"
ST=race;export GOTMPDIR="$W/fixture-tmp-1034/gotmp";build -race
(cd "$D";TMPDIR="$W/fixture-tmp-1034" GOGC=55 "$B" -test.run '^(TestDF172ComposeCuts|TestBacklogDatasetGroup1034Integration)$' -test.v -test.timeout=20m)>"$P/$ST.txt" 2>&1;r=$?;echo "$r">"$P/$ST.exit";rm -f "$B";exit "$r"
