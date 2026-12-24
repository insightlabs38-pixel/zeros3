#!/bin/bash
# controls.sh: the two frozen controls, run after the held-out families, candidate binary only.
#   c-zstd : one h-base layer recompressed by zstd -19 (tar+zstd); decoded views must refuse it (415), the object
#            bytes must be unchanged, and the gzip original next to it must still decode to its DiffID.
#   c-cross: the newest h-base image pulled incrementally by a client that holds the newest dev-rt image.
set -u
F=/home/user/f56; R=$F/raw/controls; mkdir -p $R
P=$F/bin/f56panel-ctl; B=$F/bin/zeros3-cand
export F56_ADDR=127.0.0.1:19857 F56_AK=DF125ACCESSKEY000000 F56_SK=df125secretkey000000000000000000000000000
L=$(python3 -c 'import json;im=[json.loads(l) for l in open("/home/user/f56data/hbase/images.jsonl")][-1];l=im["layers"][0];print(l["digest"][7:],l["diffid"])')
set -- $L; D=$1; DIFF=$2
W=/tmp/f56ctl; rm -rf $W; mkdir -p $W/store
GZ=/home/user/f56data/hbase/blobs/sha256/$D
{
echo "# c-zstd $(date -u +%FT%TZ) bin $(sha256sum $B | cut -c1-12) layer sha256:$D DiffID $DIFF"
gzip -dc $GZ > $W/l.tar
echo "tar sha256:$(sha256sum $W/l.tar | cut -d' ' -f1) bytes $(stat -c%s $W/l.tar)"
zstd -q -19 -T1 $W/l.tar -o $W/l.tar.zst
echo "zstd bytes $(stat -c%s $W/l.tar.zst) sha256 $(sha256sum $W/l.tar.zst | cut -d' ' -f1) (gzip $(stat -c%s $GZ))"
$B serve -addr $F56_ADDR -store $W/store -access-key $F56_AK -secret-key $F56_SK -maintenance-interval 0 > $W/serve.log 2>&1 &
SP=$!; sleep 1
$P s3 PUT /ctl > /dev/null 2>$W/e; tail -1 $W/e
$P s3 PUT /ctl/zst $W/l.tar.zst > /dev/null 2>$W/e; echo "put zst $(tail -1 $W/e)"
$P s3 PUT /ctl/gz $GZ > /dev/null 2>$W/e; echo "put gz $(tail -1 $W/e)"
for q in "" "&index=tar" "&index=skeleton"; do
  $P s3 GET "/_zeros3/v1/decoded?bucket=ctl&key=zst$q" > $W/o 2>$W/e; echo "decoded zst${q:-} $(tail -1 $W/e) body $(head -c 160 $W/o | tr '\n' ' ')"
done
$P s3 GET /ctl/zst > $W/o 2>$W/e; echo "get zst $(tail -1 $W/e) same_bytes=$(cmp -s $W/o $W/l.tar.zst && echo yes || echo NO)"
$P s3 GET /ctl/gz > $W/o 2>$W/e; echo "get gz $(tail -1 $W/e) same_bytes=$(cmp -s $W/o $GZ && echo yes || echo NO)"
$P s3 GET "/_zeros3/v1/decoded?bucket=ctl&key=gz" > $W/o 2>$W/e; echo "decoded gz $(tail -1 $W/e) sha256:$(sha256sum $W/o | cut -d' ' -f1) diffid_match=$([ sha256:$(sha256sum $W/o | cut -d' ' -f1) = $DIFF ] && echo yes || echo NO)"
kill $SP; wait $SP 2>/dev/null
$B verify -store $W/store -deep 2>&1 | tail -1
} > $R/c-zstd.txt 2>&1
rm -f $R/c-cross.jsonl
$P incpull -bin $B -arm c-cross -work /tmp/f56w/ctl-cross -out $R/c-cross.jsonl -layout /home/user/f56data/hbase -keys named \
  -existing /tmp/f56keep/heldout-base-pin -from 3 -held /home/user/f56data/dev:3 -reps 2 > $R/c-cross.log 2>&1
python3 $F/code/inc_summary.py $R/c-cross.jsonl > $R/c-cross.txt
echo CTLDONE >> $R/c-cross.txt
