import json,hashlib,struct,sys
for c in ('pypi','go','gh'):
    d={}
    for l in open(c+'.ndjson','rb'):
        l=l.rstrip(b'\n'); d[json.loads(l)['id'].encode()]=l
    h=hashlib.sha256()
    for k in sorted(d): h.update(struct.pack('<I',len(k))+k+hashlib.sha256(d[k]).digest())
    print(c,h.hexdigest()==json.load(open(c+'.id'))['digest'])
