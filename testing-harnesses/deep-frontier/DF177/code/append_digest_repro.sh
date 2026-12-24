cd /home/user/df177; . ./env.sh; Z=$1; F=$2; P=$3; B=${4:-262144}; EP=http://127.0.0.1:$P; d=rq$P; rm -rf $d; $Z serve -addr 127.0.0.1:$P -store $d >rq$P.log 2>&1 & S=$!; for k in $(seq 100); do curl -s -o /dev/null $EP/ && break; sleep .02; done
python3 -c "from s3 import S3; S3('127.0.0.1:$P').req('PUT','/s')"; cat $F | $Z append -endpoint $EP -batch-bytes $B - s3://s/x >/dev/null
python3 - $P $F <<'Y'
import sys,json,hashlib; from s3 import S3
c=S3('127.0.0.1:'+sys.argv[1]); src=open(sys.argv[2],'rb').read()
try:
    s,_,b=c.req('GET','/s/x'); print('online GET',s,len(b),b==src)
except Exception as e: print('online GET broke off:',repr(e)[:120])
c=S3('127.0.0.1:'+sys.argv[1]); s,h,b=c.req('GET','/_zeros3/v1/object','bucket=s&key=x'); d=json.loads(b); at=0; ks=[k for k in d if isinstance(d[k],list)]
for ch in d[ks[0]]:
    p=src[at:at+ch['length']]
    if hashlib.sha256(p).hexdigest()!=ch['sha256']: print('chunk at',at,'length',ch['length'],'has digest',ch['sha256'][:16],'not',hashlib.sha256(p).hexdigest()[:16])
    at+=ch['length']
print('size',at,len(src),'chunks',len(d[ks[0]]))
Y
kill -INT $S; wait $S; $Z gc -store $d 2>&1 | grep -E 'live set|missing'; ls $d/tmp
