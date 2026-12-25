#!/bin/bash
# The real binary, a server and its ordinary clients below an owner's prefix. usage: cli.sh NEW PIN DIR
set -eu; Z=$1; PIN=$2; D=$3; P=${PORT:-19184}; mkdir -p "$D"; cd "$D"
export AWS_ACCESS_KEY_ID=owner-lab-key AWS_SECRET_ACCESS_KEY=owner-lab-secret-0123456789 AWS_REGION=us-east-1
U=http://127.0.0.1:$P
trap 'kill $PID 2>/dev/null || true' EXIT
up() { "$Z" serve -store "$1" -addr 127.0.0.1:$P -access-key $AWS_ACCESS_KEY_ID -secret-key $AWS_SECRET_ACCESS_KEY >>log 2>&1 & PID=$!; for i in $(seq 100); do curl -s -o /dev/null $U/ && return; sleep .05; done; exit 9; }
down() { kill $PID; wait $PID || true; }
j() { python3 -c "import json,sys;d=json.load(sys.stdin);print(eval(sys.argv[1]))" "$1"; }
s3() { m=$1; shift; curl -sS -f -X "$m" --aws-sigv4 aws:amz:us-east-1:s3 --user "$AWS_ACCESS_KEY_ID:$AWS_SECRET_ACCESS_KEY" "$@"; }
say() { echo "== $*"; }
no() { if "$@" >out.no 2>&1; then echo "NOT REFUSED: $*"; exit 1; fi; echo "refused: $(tail -1 out.no | cut -c1-150)"; }

up s; say create
"$Z" owner create -endpoint $U alpha | j 'd["name"],d["state"]'
"$Z" owner create -endpoint $U beta >/dev/null
A=$U/_zeros3/owner/alpha; B=$U/_zeros3/owner/beta
say "S3 clients (curl) below the prefix"
s3 PUT $A/docs; s3 PUT $B/other; echo hello >f; head -c 3000000 /dev/urandom >big
s3 PUT -T f $A/docs/x/hello; s3 GET $A/docs/x/hello
s3 GET $A/ | grep -o '<Name>[^<]*' ; no s3 GET $B/docs/x/hello; no s3 PUT $B/docs
say "zeros3's clients"
"$Z" sync -endpoint $A big s3://docs/big 2>&1 | tail -2; s3 GET $A/docs/big | cmp - big
"$Z" append -endpoint $A f s3://docs/log 2>&1 | tail -1; s3 GET $A/docs/log
"$Z" compose -endpoint $A s3://docs/x/hello s3://docs/log s3://docs/two >/dev/null; s3 GET $A/docs/two
no "$Z" compose -endpoint $B s3://docs/x/hello s3://other/stolen
V=$("$Z" volume create -endpoint $A -size 1048576 | j 'd["volume"]'); "$Z" volume write -endpoint $A -offset 4096 $V <f >/dev/null
no "$Z" volume show -endpoint $B $V
C=$("$Z" capture create -endpoint $A -name app docs=s3://docs disk=volume:$V | j 'd["series"]')
"$Z" snapshot list -endpoint $B 2>&1 | tail -1
no "$Z" capture show -endpoint $B $C
K="-from-access-key $AWS_ACCESS_KEY_ID -from-secret-key $AWS_SECRET_ACCESS_KEY -to-access-key $AWS_ACCESS_KEY_ID -to-secret-key $AWS_SECRET_ACCESS_KEY"
no "$Z" transfer -from $A -to $U $K -volume $V
S=$("$Z" snapshot list -endpoint $A | awk 'NR==2{print $1}'); no "$Z" snapshot restore -endpoint $A $S s3://docs/r
"$Z" snapshot export -endpoint $A -tar snap.tar $S >/dev/null; tar tf snap.tar | head -2
echo '{"t":"2026-12-25T00:00:00Z","s":"a"}' >l; "$Z" stream append -endpoint $A -time t -series s l s3://docs/st >/dev/null; "$Z" stream read -endpoint $A s3://docs/st
"$Z" archive create -endpoint $A -all -compression off -out mine.tar | j 'len(d["roots"])'
"$Z" owner show -endpoint $U alpha | j '[(r["root"].split(":")[0],r.get("objects"),r.get("head")) for r in d["roots"]]'
say "archive online, detach, delete with proof, restore elsewhere"
"$Z" owner archive -endpoint $U -out live.tar alpha | j 'len(d["roots"])'
"$Z" owner detach -endpoint $U -drop-history alpha | j 'd["state"]'; no s3 GET $A/docs/x/hello
down
"$Z" owner archive -store s -out rest.tar alpha >/dev/null
no "$Z" owner delete -store s -archived live.tar alpha
"$Z" owner delete -store s -archived rest.tar alpha | j 'd["state"],len(d["roots"])'
"$Z" gc -store s -apply >/dev/null 2>&1; "$Z" verify -store s -deep >/dev/null && echo verified
"$Z" owner list -store s | j '[(o["name"],o["counts"]) for o in d["owners"]],d["unowned_counts"]'
for f in live rest; do "$Z" owner restore -store r.$f -rename docs=papers $f.tar | j 'd["name"],d["state"],d["counts"]'
 up r.$f; s3 GET $U/papers/big | cmp - big; "$Z" volume read -endpoint $A -offset 4096 -length 6 $V; "$Z" capture verify -store /nonexistent $C >/dev/null 2>&1 || true; down
 "$Z" capture verify -store r.$f $C >/dev/null && echo "capture whole"; "$Z" verify -store r.$f -deep >/dev/null && echo verified; done
say "the build before DF184 on a store with owners"
"$PIN" verify -store r.rest -deep >/dev/null && echo "pin verifies"; "$PIN" gc -store r.rest -apply >/dev/null 2>&1 && echo "pin collects"
"$PIN" archive create -store r.rest -all -out all.tar >/dev/null && "$PIN" archive import -store r.pin all.tar >/dev/null
"$Z" owner show -store r.pin alpha | j 'd["state"],d["counts"]'
"$Z" owner attach -store r.pin alpha | j 'd["state"]'; up r.pin; s3 GET $U/papers/big | cmp - big; down; echo done
