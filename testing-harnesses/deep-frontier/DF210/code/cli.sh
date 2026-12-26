#!/bin/bash
# cli.sh ZEROS3 XDELTA3 WORK: the commands, between two servers and files, with xdelta3 on either side; every result compared.
set -eu
Z=$1; X=$2; W=$3; export AWS_ACCESS_KEY_ID=ak AWS_SECRET_ACCESS_KEY=secretkey
rm -rf "$W"; mkdir -p "$W"; cd "$W"
trap 'kill $A $B 2>/dev/null || true' EXIT
$Z serve -store a -addr 127.0.0.1:19111 -access-key ak -secret-key secretkey >a.log 2>&1 & A=$!
$Z serve -store b -addr 127.0.0.1:19112 -access-key ak -secret-key secretkey >b.log 2>&1 & B=$!
EA="-endpoint http://127.0.0.1:19111"; EB="-endpoint http://127.0.0.1:19112"
S="curl -sSf --aws-sigv4 aws:amz:us-east-1:s3 --user ak:secretkey"
until $S -X PUT http://127.0.0.1:19111/b 2>/dev/null && $S -X PUT http://127.0.0.1:19112/b 2>/dev/null; do sleep .1; done
python3 - <<'P'
import random
random.seed(7); a=bytearray(random.randbytes(3_000_000)+bytes(2_000_000)+b"text and more "*70000)
b=bytearray(a); b[500_000:500_100]=b"!"*100; b[1_000_000:1_000_000]=random.randbytes(5000); b+=b"the end"
open('old','wb').write(a); open('new','wb').write(b)
P
id() { sed -n 's/.*"\(tree\|volume\)": "\([0-9a-f-]*\)".*/\2/p' | head -1; }
same() { cmp new "$1" && echo "ok   $2"; }
$S -T old http://127.0.0.1:19111/b/old; $S -T new http://127.0.0.1:19111/b/new; $S -T old http://127.0.0.1:19112/b/k
T=$($Z compose $EB s3://b/k tree:new/dir | id); V=$($Z compose $EB s3://b/k volume:new | id)
$Z patch create $EA -base s3://b/old -out p s3://b/new >info; $Z patch show p | grep -q '"zeros3_patch": 1'
$Z patch apply $EB -base s3://b/k p s3://b/k2 >/dev/null; $S http://127.0.0.1:19112/b/k2 >o; same o "object to object"
$Z patch apply $EB -base tree:$T/dir p tree:$T/dir >/dev/null; $Z tree cat $EB $T dir >o; same o "file in place"
$Z patch apply $EB -base volume:$V p volume:$V >/dev/null; $Z volume export $EB -out ov $V >/dev/null; same ov "volume in place"
$Z patch apply $EB -base tree:$T@1/dir p volume:new >r; $Z volume export $EB -out ow $(id <r) >/dev/null; same ow "older file to a new volume"
$Z patch apply -base old p oz >/dev/null; same oz "on this computer"
$X -f -d -s old p ox; same ox "by xdelta3"
$X -f -e -s old new px; $Z patch apply $EB -base volume:$V@1 px s3://b/k3 >/dev/null; $S http://127.0.0.1:19112/b/k3 >o; same o "xdelta3's patch, on the server"
$Z patch create -base old -out - new 2>/dev/null | $Z patch apply $EB -base s3://b/k - s3://b/k4 >/dev/null; $S http://127.0.0.1:19112/b/k4 >o; same o "of local files, through a pipe"
$Z patch create $EA -out all s3://b/new >/dev/null; $Z patch apply all of >/dev/null; same of "without a base"
no() { if "$@" >/dev/null 2>e; then echo "FAIL $*"; exit 1; else echo "no   $(head -c 150 e)"; fi; }
no $Z patch apply $EB -base s3://b/k2 p s3://b/x; no $Z patch apply -base new p x; no $Z patch apply $EB p s3://b/x; no $Z patch apply $EB -if-none-match -base s3://b/k p s3://b/k2
no $Z patch create -base old -out x s3://b/new; no $Z patch apply $EB -base old p s3://b/x; no $Z patch show old; test ! -e x
kill $A $B; wait $A $B || true; $Z verify -store b >/dev/null && echo "ok   verify"
