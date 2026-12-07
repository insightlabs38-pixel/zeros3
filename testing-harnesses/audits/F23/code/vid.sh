set -u
# vid.sh: versionId on single-object GET, HEAD and DELETE through zeros3 serve (scratch store).
ZBIN=/home/user/bin/zeros3; W=/home/user/f23w/vid; BPORT=19530 PPORT=19531 CPORT=19532 LPORT=19533
source /home/user/f23/code/f23lib.sh
O=$W/o; rm -rf $W/store $O; mkdir -p $W/store $O
python3 -I - $O <<'PY'
import os,sys,hashlib,json
o=sys.argv[1]
for n,b in (('v1',b'version-one\n'*1000),('v2',b'VERSION-TWO\n'*900)):
    open(f'{o}/{n}.bin','wb').write(b)
    open(f'{o}/{n}.jsonl','w').write(json.dumps({'key':'k','sha':hashlib.sha256(b).hexdigest(),'size':len(b),'file':f'{o}/{n}.bin'})+'\n')
PY
start_local
lg mkbucket -manifest $O/v1.jsonl -bucket b >/dev/null
lg put -manifest $O/v1.jsonl -bucket b -lane p -out $O/p1.jsonl; lg put -manifest $O/v2.jsonl -bucket b -lane p -out $O/p2.jsonl
stopp local
$ZBIN versions -store $W/store -bucket b -key k -json > $O/versions.json
H=$(python3 -I -c "import json,sys; print([v['version_id'] for v in json.load(open(sys.argv[1])) if v['status']=='historical'][0])" $O/versions.json)
start_local
S() { curl -sS --aws-sigv4 "aws:amz:$REG:s3" --user "$AK:$SK" "$@"; }
echo "GET ?versionId=<historical id>: $(S -o $O/g1 -w '%{http_code}' "http://127.0.0.1:$LPORT/b/k?versionId=$H") bytes=$(stat -c%s $O/g1) is_v1=$(cmp -s $O/g1 $O/v1.bin && echo yes || echo no) is_v2=$(cmp -s $O/g1 $O/v2.bin && echo yes || echo no)"
echo "GET ?versionId=bogus: $(S -o $O/g2 -w '%{http_code}' "http://127.0.0.1:$LPORT/b/k?versionId=bogus") is_v2=$(cmp -s $O/g2 $O/v2.bin && echo yes || echo no)"
echo "HEAD ?versionId=<historical id>: $(S -I -o /dev/null -w '%{http_code} len=%header{content-length}' "http://127.0.0.1:$LPORT/b/k?versionId=$H")"
echo "DELETE ?versionId=<historical id>: $(S -X DELETE -o $O/d1 -w '%{http_code}' "http://127.0.0.1:$LPORT/b/k?versionId=$H")"
echo "GET current after: $(S -o $O/g3 -w '%{http_code}' "http://127.0.0.1:$LPORT/b/k")"
stopp local
$ZBIN versions -store $W/store -bucket b -key k -json > $O/versions-after.json
python3 -I -c "import json,sys; print('history after:', [(v['size'],v['status']) for v in json.load(open(sys.argv[1]))])" $O/versions-after.json
