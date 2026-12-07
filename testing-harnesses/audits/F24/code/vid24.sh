#!/usr/bin/env bash
# F23-013 on the F24 baseline: does serve honour, ignore or refuse ?versionId?
# usage: ZBIN=... W=... vid24.sh   (prints a receipt; exits 0)
set -u
. "$(dirname "$0")/f24lib.sh"
rm -rf "$W/store"; start_serve "$W/store" || exit 2
printf 'version-one-%.0s' $(seq 100) >"$W/v1"; printf 'version-two-%.0s' $(seq 120) >"$W/v2"
c24 mkbucket -b vb
c24 raw -m PUT -p /vb/obj -body "$W/v1" | head -1
c24 raw -m PUT -p /vb/obj -body "$W/v2" | head -1
VJ=$("$ZBIN" versions -store "$W/store" -bucket vb -key obj -json)
CUR=$(echo "$VJ" | python3 -c 'import json,sys;r=json.load(sys.stdin);print([x["version_id"] for x in r if x["status"]=="current"][0])')
OLD=$(echo "$VJ" | python3 -c 'import json,sys;r=json.load(sys.stdin);print([x["version_id"] for x in r if x["status"]=="historical"][0])')
echo "versions: current=$CUR historical=$OLD"
echo "sha v1=$(sha256sum <"$W/v1"|cut -c1-16) v2=$(sha256sum <"$W/v2"|cut -c1-16)"
for q in "versionId=$OLD" "versionId=null" "versionId=nonexistent-0000"; do
  echo "--- GET ?$q"; c24 raw -m GET -p /vb/obj -q "$q" | head -1
  echo "--- HEAD ?$q"; c24 raw -m HEAD -p /vb/obj -q "$q" | head -1
done
echo "--- copy-source with ?versionId (expect refusal)"; c24 raw -m PUT -p /vb/copy -h "X-Amz-Copy-Source:/vb/obj?versionId=$OLD" | head -3
printf '<Delete><Object><Key>obj</Key><VersionId>%s</VersionId></Object></Delete>' "$OLD" >"$W/del.xml"
echo "--- DeleteObjects with VersionId (expect per-key error)"; c24 raw -m POST -p /vb -q delete -body "$W/del.xml" -h "Content-MD5:$(openssl md5 -binary "$W/del.xml" | base64)" | head -4
echo "--- DELETE ?versionId=$OLD (historical id)"; c24 raw -m DELETE -p /vb/obj -q "versionId=$OLD" | head -1
echo "--- GET current after that DELETE"; c24 raw -m GET -p /vb/obj | head -1
"$ZBIN" versions -store "$W/store" -bucket vb -key obj
stop_serve
