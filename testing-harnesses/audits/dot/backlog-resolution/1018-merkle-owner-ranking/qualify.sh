#!/bin/bash
W="$1";G="$2";P="$W/merklerank1018-study";D=/tmp/zs-merklerank1018-qual;B="$W/fixture-tmp-1018/qual.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1018_ROOT="$W"
if [ ! -e "$P/owner-narrow/zeros3_narrow_owner_00_test.go" ];then
 go run /tmp/zs-extract-1018.go "$P/owner-narrow" 'TestRepCatalogAmbiguityAndOrderIndependence,TestRepMerkleRevisionChainSections,TestRepMerkleVirtualSectionReuse,Store.PutObject,Store.PutObjectChecked,Store.GetObject,Store.GetObjectRange,Store.readManifestRange' "$W/f48-independent/zeros3_rep_test.go" "$W/f48-independent/zeros3_test.go" "$W/f48-independent/zeros3_g1_test.go" > "$P/extract.txt" 2>&1;r=$?;echo "$r">"$P/extract.exit";test "$r" = 0 || exit "$r"
fi
cp "$P/owner-narrow/"*test.go "$D/";cp "$P/owner-narrow/"*test.go "$P/"
build(){ find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
(cd "$D";go test -c "$@" -o "$B" *.go)>"$P/$ST-build.txt" 2>&1;r=$?;echo "$r">"$P/$ST-build.exit";test "$r" = 0 || exit "$r";}
ST=identity-update;build
(cd "$D";TMPDIR="$W/fixture-tmp-1018" GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m)>"$P/$ST.txt" 2>&1;r=$?;echo "$r">"$P/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B"
ST=qual;build
(cd "$D";TMPDIR="$W/fixture-tmp-1018" GOGC=90 "$B" -test.run '^(TestBacklogMerkleRank1018Holdout|TestDF45ProducerIdentity|TestRepCatalogAmbiguityAndOrderIndependence|TestRepMerkleRevisionChainSections|TestRepMerkleVirtualSectionReuse)$' -test.v -test.timeout=30m)>"$P/$ST.txt" 2>&1;r=$?;echo "$r">"$P/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B"
ST=race;export GOTMPDIR="$W/fixture-tmp-1018/gotmp";build -race
(cd "$D";TMPDIR="$W/fixture-tmp-1018" GOGC=55 ZEROS3_1018_SMALL=1 "$B" -test.run '^(TestBacklogMerkleRank1018|TestBacklogMerkleRank1018Holdout|TestRepCatalogAmbiguityAndOrderIndependence|TestRepMerkleRevisionChainSections)$' -test.v -test.timeout=30m)>"$P/$ST.txt" 2>&1;r=$?;echo "$r">"$P/$ST.exit";rm -f "$B";exit "$r"
