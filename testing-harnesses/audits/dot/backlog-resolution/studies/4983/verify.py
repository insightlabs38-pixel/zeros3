import sys,pathlib,json,base64
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
root=pathlib.Path(sys.argv[1]);trusted=[base64.b64decode(x,validate=True) for x in json.loads((root/'trust.json').read_bytes())]
def pae(t,b):
 t=t.encode();return b'DSSEv1 '+str(len(t)).encode()+b' '+t+b' '+str(len(b)).encode()+b' '+b
expected=(root/'expected.jsonl').read_bytes().splitlines()
out=[]
for f in ('python-envelopes.jsonl','go-envelopes.jsonl'):
 envelopes=list(map(json.loads,(root/f).read_bytes().splitlines()))
 assert len(envelopes)==len(expected)
 for e,want in zip(envelopes,expected):
  assert e['payloadType']=='application/vnd.in-toto+json'
  body=base64.b64decode(e['payload'],validate=True);assert body==want
  seen=set()
  for s in e['signatures']:
   sig=base64.b64decode(s['sig'],validate=True)
   for p in trusted:
    try:Ed25519PublicKey.from_public_bytes(p).verify(sig,pae(e['payloadType'],body));seen.add(p);break
    except Exception:pass
  assert len(seen)==2
 print(json.dumps(dict(file=f,statements=len(expected),distinct_trusted_threshold=2,exact=True,test_only=True),sort_keys=True))
