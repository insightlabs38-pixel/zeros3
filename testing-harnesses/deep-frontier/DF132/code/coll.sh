#!/bin/bash
# coll.sh BIN SET FAMILY [env=..]: import one collection over S3 with online maintenance, converge, quiet, read back
S=$(dirname $(readlink -f $0)); b=$1 set=$2 f=$3; shift 3
env "$@" $S/bin/s3panel -lane import -online -sys zeros3 -bin $S/bin/zeros3-$b -arm $b -clean=false -work $S/w/coll -out $S/out/coll-$set.jsonl -corpus $S/c/${CS:-dev} -only $f > $S/out/coll.txt 2>&1 || { echo "$b $f FAILED"; tail -c 700 $S/out/coll.txt; }
tail -1 $S/out/coll-$set.jsonl | python3 -c "
import json,sys; r=json.loads(sys.stdin.read()); print('$b $f', json.dumps(r)[:900])"
rm -rf $S/st/$b-$f; mv $S/w/coll/store $S/st/$b-$f
