#!/bin/bash
# ab.sh A.test B.test [reps] [maxbytes]: alternate two compiled test binaries over the DF29 codec panel
# (TestDF29CodecPanel, corpus in $W/corpus) and compare stored bytes, stream digests and best-of-reps speed.
A=$1; B=$2; R=${3:-3}; M=${4:-1048576}; W=${W:-/tmp/df29}
rm -f $W/ab-A.jsonl $W/ab-B.jsonl
for i in $(seq $R); do
  for x in A B; do
    bin=$A; [ $x = B ] && bin=$B
    DF29_DIR=$W/corpus DF29_MAX=$M DF29_OUT=$W/ab-$x.jsonl $bin -test.run TestDF29CodecPanel >/dev/null 2>&1
  done
done
python3 -I - $W/ab-A.jsonl $W/ab-B.jsonl <<'PY'
import json, collections, sys
def load(f):
    d = collections.defaultdict(list)
    for l in open(f):
        r = json.loads(l); d[r['object']].append(r)
    return d
a, b = load(sys.argv[1]), load(sys.argv[2])
ta = tb = da = db = 0
for k in sorted(a):
    ra, rb = a[k], b[k]
    if ra[0]['stored'] == ra[0]['bytes']:
        continue
    ea = max(r['enc_mbs'] for r in ra); eb = max(r['enc_mbs'] for r in rb)
    xa = max(r['dec_mbs'] for r in ra); xb = max(r['dec_mbs'] for r in rb)
    n = ra[0]['bytes']; ta += n/ea; tb += n/eb; da += ra[0]['coded_bytes']/xa; db += rb[0]['coded_bytes']/xb
    print(f"{k:30} {ra[0]['stored']:8}->{rb[0]['stored']:8} same={ra[0]['streams_sha256']==rb[0]['streams_sha256']} enc {ea:5.2f}->{eb:5.2f} ({eb/ea:.2f}x) dec {xa:6.1f}->{xb:6.1f} ({xb/xa:.2f}x)")
print(f"TOTAL encode time ratio A/B {ta/tb:.3f}x  decode {da/db:.3f}x")
PY
