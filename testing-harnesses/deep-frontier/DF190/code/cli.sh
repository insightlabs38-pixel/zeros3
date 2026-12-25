#!/bin/bash
# cli.sh PIN NEW PORT DIR: real binaries. DIR goes into a source store by sync, from there to one store by plain replicate, to one by -wire-link-mbit 100, to one as a bundle. Copies of each are settled
# by both binaries' offline `repack -apply` (again, and -recompress): KB of packs, CPU seconds of the first. All stores are verified deep, and the pin's binary verifies what the new one wrote.
: ${S:?set S to a scratch directory}
export AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01 AWS_REGION=us-east-1
pin=$1 new=$2 p=$3 dir=$4; W=$(mktemp -d $S/cli-XXXX); set -e; cd $W; pids=; trap 'kill $pids 2>/dev/null; rm -rf $W' EXIT
serve() { $pin serve -store $W/$1 -addr 127.0.0.1:$2 > $W/$1.log 2>&1 & pids="$pids $!"; for i in $(seq 200); do curl -s -o /dev/null http://127.0.0.1:$2/ && return; sleep .03; done; return 1; }
kb() { du -s --block-size=1000 $1/packs | cut -f1; }
serve src $p; serve raw $((p+1)); serve wire $((p+2))
A=http://127.0.0.1; $new presign -h >/dev/null 2>&1 || true
mkb() { python3 - $1 <<'P'
import sys,hmac,hashlib,datetime,http.client
port=sys.argv[1]; t=datetime.datetime.now(datetime.timezone.utc); d=t.strftime("%Y%m%dT%H%M%SZ"); e=hashlib.sha256(b"").hexdigest(); host="127.0.0.1:"+port
c=f"PUT\n/b\n\nhost:{host}\nx-amz-content-sha256:{e}\nx-amz-date:{d}\n\nhost;x-amz-content-sha256;x-amz-date\n{e}"; sc=f"{d[:8]}/us-east-1/s3/aws4_request"
k=b"AWS4zeros3exampleSecretKeyForM1TestingOnly01"
for x in (d[:8],"us-east-1","s3","aws4_request"): k=hmac.new(k,x.encode(),hashlib.sha256).digest()
g=hmac.new(k,f"AWS4-HMAC-SHA256\n{d}\n{sc}\n{hashlib.sha256(c.encode()).hexdigest()}".encode(),hashlib.sha256).hexdigest()
h=http.client.HTTPConnection(host); h.request("PUT","/b",headers={"Host":host,"x-amz-date":d,"x-amz-content-sha256":e,"Authorization":f"AWS4-HMAC-SHA256 Credential=AKIAZEROS3EXAMPLE01/{sc}, SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature={g}"}); r=h.getresponse(); assert r.status==200,r.read()
P
}
for q in $p $((p+1)) $((p+2)); do mkb $q; done
$pin sync -endpoint $A:$p $dir s3://b/x/ > sync.log
r() { $pin replicate -recursive -from $A:$p -to $A:$1 $2 $3 s3://b/x/ s3://b/x/ > rep$1.log; }
r $((p+1)); r $((p+2)) -wire-link-mbit 100
id=$($pin snapshot create -endpoint $A:$p -json s3://b/x/ | python3 -c 'import json,sys; d=json.load(sys.stdin); print(d.get("snapshot_id") or d.get("SnapshotID") or d)')
$pin bundle export -endpoint $A:$p -snapshot $id -compression auto -out $W/f.zb > exp.log
kill $pids; wait $pids 2>/dev/null || true; pids=
cp -r raw bun; $pin bundle import -h > /dev/null 2>&1 || true
$pin repack -store bun -apply >/dev/null; rm -rf bun; mkdir bun; $pin bundle import -store bun -in f.zb > imp.log
for w in raw wire bun; do line="$(basename $dir) $w arrived $(kb $w)"; for a in pin new; do cp -r $w $w-$a
 t=$( { /usr/bin/env bash -c "TIMEFORMAT='%U %S'; time ${!a} repack -store $w-$a -apply > $w-$a.log" ; } 2>&1 | awk 'NF==2{print $1+$2}'); line="$line | $a $(kb $w-$a)"
 ${!a} repack -store $w-$a -apply > again.log; line="$line again $(kb $w-$a) cpu $t"
 $pin verify -deep -store $w-$a > ver.log 2>&1 || { tail -3 ver.log; exit 1; }
 ${!a} repack -store $w-$a -apply -recompress >/dev/null; line="$line recompress $(kb $w-$a)"; done; echo "$line"; done
