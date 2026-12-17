#!/usr/bin/env bash
# DF55 D55-V: silent destructive interpretation of object/bucket query parameters, via real signed requests.
# usage: ZBIN=engine W=scratch BIN=dir-with-f24c LIB=f24lib.sh repro_dispatch.sh
set -u
. "$LIB"
rm -rf "$W/store"; : >"$W/serve.log"
start_serve "$W/store" -maintenance gc -maintenance-keep-versions 0 -maintenance-interval 1s || exit 2
printf 'version-one-%.0s' $(seq 100) >"$W/v1"; printf 'version-two-%.0s' $(seq 120) >"$W/v2"
printf '<Tagging><TagSet><Tag><Key>a</Key><Value>b</Value></Tag></TagSet></Tagging>' >"$W/tag.xml"
c24 mkbucket -b vb; c24 mkbucket -b empty1; c24 mkbucket -b empty2
c24 raw -m PUT -p /vb/obj -body "$W/v1" | head -1
c24 raw -m PUT -p /vb/obj -body "$W/v2" | head -1
for k in t1 t2 t3; do c24 raw -m PUT -p /vb/$k -body "$W/v1" | head -1; done
case_() { echo "--- $*"; c24 raw "$@" | head -1; }
case_ -m DELETE -p /vb/obj -q "versionId=nonexistent-0000"
case_ -m GET -p /vb/obj
case_ -m DELETE -p /vb/t1 -q "tagging="
case_ -m GET -p /vb/t1
case_ -m PUT -p /vb/t2 -q "tagging=" -body "$W/tag.xml"
case_ -m GET -p /vb/t2
case_ -m DELETE -p /vb/t3 -q "versionId=%zz"
case_ -m GET -p /vb/t3
case_ -m DELETE -p /empty1 -q "cors="
case_ -m HEAD -p /empty1
case_ -m PUT -p /empty2 -q "versioning=" -body "$W/tag.xml"
case_ -m GET -p /vb -q "versions="
c24 raw -m PUT -p /vb/other -body "$W/v2" | head -1
sleep 4
echo "--- history of obj after passes (keep-versions 0)"
stop_serve
"$ZBIN" versions -store "$W/store" -bucket vb -key obj 2>&1 | head -5
