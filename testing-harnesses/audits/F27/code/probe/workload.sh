#!/bin/bash
# usage: workload.sh BIN COVDIR STORE PORT [serve-extra-args...]   (env passes through)
unset AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN
BIN=$1; export GOCOVERDIR=$2; ST=$3; PORT=$4; shift 4; EXTRA="$*"
D=/home/user/f27/probe/data; export EP=http://127.0.0.1:$PORT
source /home/user/f27/probe/s3.sh
mkdir -p $GOCOVERDIR
log() { echo "## $*"; }
serve() { $BIN serve -store $ST -addr 127.0.0.1:$PORT $EXTRA > $ST.serve.log 2>&1 & SP=$!; for i in $(seq 50); do curl -s -o /dev/null $EP/ && break; sleep 0.1; done; }
stop() { kill -INT $SP; wait $SP; echo "serve exit $?"; }
serve
log s3 ops
s3 PUT /b1; s3 PUT /b2
for i in $(seq 0 39); do s3 PUT /b1/dir$((i%4))/small$i --data-binary @$D/small$i >/dev/null; done
for i in $(seq 0 5); do s3 PUT /b1/med/med$i --data-binary @$D/med$i >/dev/null; done
s3 PUT /b1/big/text --data-binary @$D/bigtext; s3 PUT /b1/big/rand --data-binary @$D/bigrand
s3 PUT /b1/big/text --data-binary @$D/bigtext2   # new version of same key
s3 PUT /b1/dir0/small0 --data-binary @$D/small1   # overwrite small
s3 GET /b1/big/text; s3 GET /b1/big/rand -H 'Range: bytes=1000-200000'; s3 HEAD /b1/med/med1
s3 GET /b1/dir1/small5; s3 GET '/b1?list-type=2&prefix=dir'; s3 GET '/b1?list-type=2&delimiter=/'; s3 GET '/b1?versions'
s3 GET /b1/dir1/small5 -H 'If-None-Match: "x"'; s3 PUT /b2/copy -H 'x-amz-copy-source: /b1/med/med2'
s3 PUT /b2/copybig -H 'x-amz-copy-source: /b1/big/text'
up=$(s3o POST '/b1/mpu/obj?uploads' | grep -oE '<UploadId>[^<]+' | sed 's/<UploadId>//')
e1=$(curl -sS -D - -o /dev/null --aws-sigv4 "aws:amz:us-east-1:s3" --user "AKIAZEROS3EXAMPLE01:zeros3exampleSecretKeyForM1TestingOnly01" -X PUT "$EP/b1/mpu/obj?partNumber=1&uploadId=$up" --data-binary @$D/part1 | grep -i '^etag' | tr -d '\r' | cut -d' ' -f2)
e2=$(curl -sS -D - -o /dev/null --aws-sigv4 "aws:amz:us-east-1:s3" --user "AKIAZEROS3EXAMPLE01:zeros3exampleSecretKeyForM1TestingOnly01" -X PUT "$EP/b1/mpu/obj?partNumber=2&uploadId=$up" --data-binary @$D/part2 | grep -i '^etag' | tr -d '\r' | cut -d' ' -f2)
s3 POST "/b1/mpu/obj?uploadId=$up" --data-binary "<CompleteMultipartUpload><Part><PartNumber>1</PartNumber><ETag>$e1</ETag></Part><Part><PartNumber>2</PartNumber><ETag>$e2</ETag></Part></CompleteMultipartUpload>"
s3 GET /b1/mpu/obj
s3 DELETE /b1/dir3/small39
s3 POST '/b1?delete' --data-binary '<Delete><Object><Key>dir3/small35</Key></Object><Object><Key>dir3/small31</Key></Object></Delete>' -H 'Content-MD5: '"$(printf '<Delete><Object><Key>dir3/small35</Key></Object><Object><Key>dir3/small31</Key></Object></Delete>' | openssl md5 -binary | base64)"
log snapshot/fork/inspect/diff/sync via server
$BIN snapshot create -endpoint $EP -json s3://b1/ > $ST.snap.json 2>&1; echo "snapshot create $?"
$BIN snapshot list -endpoint $EP >/dev/null 2>&1; echo "snapshot list $?"
$BIN fork -endpoint $EP s3://b1/ s3://b3/ >/dev/null 2>&1; echo "fork $?"
$BIN inspect -endpoint $EP s3://b1/big/text >/dev/null 2>&1; echo "inspect $?"
$BIN diff -from $EP -to $EP s3://b1/big/text s3://b2/copybig >/dev/null 2>&1; echo "diff $?"
$BIN sync -endpoint $EP $D/med0 s3://b2/synced >/dev/null 2>&1; echo "sync $?"
$BIN sync -endpoint $EP $D/bigtext2 s3://b2/syncbig >/dev/null 2>&1; echo "sync big $?"
s3 GET /b2/syncbig
stop
log offline maintenance
SNAP=$(grep -oE '"(snapshot_id|id)": *"[^"]+"' $ST.snap.json 2>/dev/null | head -1 | sed 's/.*: *"//;s/"//')
for c in "stats -store $ST" "verify -store $ST" "verify -store $ST -deep" "versions -store $ST -bucket b1 -key big/text" "gc -store $ST" "gc -store $ST -apply" "compact -store $ST" "stats -store $ST" "repack -store $ST -apply" "verify -store $ST -deep" "scrub -store $ST" "tier status -store $ST" "locator-build -store $ST" "namespace-checkpoint -store $ST" "journal inspect -store $ST" "journal seal -store $ST" "doctor -store $ST" "doctor -store $ST -deep"; do
  $BIN $c >/dev/null 2>&1; echo "$c -> $?"
done
$BIN bundle export -store $ST -snapshot "$SNAP" -out $ST.bundle >/dev/null 2>&1; echo "bundle export $?"
$BIN bundle inspect -in $ST.bundle >/dev/null 2>&1; echo "bundle inspect $?"
serve
log reads after compaction, more writes
s3 GET /b1/big/text; s3 GET /b1/big/rand -H 'Range: bytes=5000000-5100000'; s3 GET /b1/dir2/small6; s3 GET '/b1?list-type=2'
for i in $(seq 0 9); do s3 PUT /b2/after$i --data-binary @$D/small$i >/dev/null; done
s3 GET /b1/mpu/obj; s3 DELETE /b1/big/rand
stop
$BIN gc -store $ST -apply >/dev/null 2>&1; echo "gc2 $?"; $BIN verify -store $ST -deep >/dev/null 2>&1; echo "verify2 $?"
