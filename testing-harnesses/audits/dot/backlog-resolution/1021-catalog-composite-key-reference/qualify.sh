#!/bin/bash
W="$1";G="$2";P="$W/catkeys1021-study";D=/tmp/zs-catkeys1021-qual;B="$W/fixture-tmp-1021/qual.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1021_ROOT="$W"
build(){ find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
(cd "$D";go test -c "$@" -o "$B" *.go)>"$P/$ST-build.txt" 2>&1;r=$?;echo "$r">"$P/$ST-build.exit";test "$r" = 0 || exit "$r";}
ST=identity-update;build
(cd "$D";TMPDIR="$W/fixture-tmp-1021" GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m)>"$P/$ST.txt" 2>&1;r=$?;echo "$r">"$P/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B"
ST=qual;build
(cd "$D";TMPDIR="$W/fixture-tmp-1021" GOGC=90 "$B" -test.run '^(TestBacklogCatalogKeys1021Holdout|TestDF45ProducerIdentity|TestRepCatalogAmbiguityAndOrderIndependence|TestRepMerkleRevisionChainSections|TestRepMerkleVirtualSectionReuse)$' -test.v -test.timeout=30m)>"$P/$ST.txt" 2>&1;r=$?;echo "$r">"$P/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B"
ST=race;export GOTMPDIR="$W/fixture-tmp-1021/gotmp";build -race
(cd "$D";TMPDIR="$W/fixture-tmp-1021" GOGC=55 ZEROS3_1021_SMALL=1 "$B" -test.run '^(TestBacklogCatalogKeys1021|TestBacklogCatalogKeys1021Holdout|TestRepCatalogAmbiguityAndOrderIndependence|TestRepMerkleRevisionChainSections)$' -test.v -test.timeout=30m)>"$P/$ST.txt" 2>&1;r=$?;echo "$r">"$P/$ST.exit";rm -f "$B";exit "$r"
