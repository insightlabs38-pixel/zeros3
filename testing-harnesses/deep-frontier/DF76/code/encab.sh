#!/bin/bash
# encab.sh reps cfg... (cfg = binary:depth:nice[:tag]): interleaved encode A/B; min and median total CPU per cfg
cd $(dirname $0); reps=$1; shift
IN=${FILES:-$(ls corpus/dev/{bin,bin2,json,logs,ndjson,src} | paste -sd,)}
for r in $(seq $reps); do for cfg in "$@"; do IFS=: read a d n tag <<<"$cfg"
DF76_DEPTH=$d DF76_NICE=$n DF76_ARMS=${ARMS:-nodict,dict} DF76_DEC=1 DF76_IN=$IN ./$a.test -test.run TestDF76Kernel | grep ENC | awk -v c=$cfg '{o+=$6; t+=$8} END{print c, o, t}'
done; done | python3 -c '
import sys,collections,statistics
d=collections.defaultdict(list); o={}
for l in sys.stdin:
    c,b,t=l.split(); d[c].append(float(t)); o[c]=b
for c in d: print(c, "bytes="+o[c], "min=%.3f med=%.3f n=%d"%(min(d[c]), statistics.median(d[c]), len(d[c])))'
