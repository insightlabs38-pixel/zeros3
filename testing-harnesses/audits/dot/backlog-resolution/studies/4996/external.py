import pathlib,sys,json,base64,hashlib
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
d=pathlib.Path(sys.argv[1]);lines=(d/'provenance.intoto.jsonl').read_bytes().splitlines();record=(d/'experiment.json').read_bytes();receipt=json.loads((d/'receipt.json').read_bytes());pubs=[base64.b64decode(x,validate=True) for x in json.loads((d/'public-test-keys.json').read_bytes())];env=list(map(json.loads,(d/'envelopes.jsonl').read_bytes().splitlines()))
def h(b):return hashlib.sha256(b).hexdigest()
assert len(env)==len(lines)+1==receipt['statements']+1
for i,e in enumerate(env):
 b=base64.b64decode(e['payload'],validate=True);t=e['payloadType'].encode();p=b'DSSEv1 '+str(len(t)).encode()+b' '+t+b' '+str(len(b)).encode()+b' '+b
 if i<len(lines):assert b==lines[i] and t==b'application/vnd.in-toto+json'
 else:
  assert t==b'application/vnd.zeros3.experiment-provenance-set.v1+json'
  x=json.loads(b);assert x['series']==receipt['series'] and x['generation']==receipt['generation'] and x['commitment']==receipt['commitment'] and x['record_sha256']==h(record) and x['statements_sha256']==h((d/'provenance.intoto.jsonl').read_bytes()) and x['statements']==len(lines)
 seen=set()
 for s in e['signatures']:
  v=base64.b64decode(s['sig'],validate=True)
  for k in pubs:
   try:Ed25519PublicKey.from_public_bytes(k).verify(v,p);seen.add(k);break
   except Exception:pass
 assert len(seen)==2
print(json.dumps(dict(statements=len(lines),set_manifest=True,record_sha256=h(record),trusted=2,exact=True,public_test_only=True),sort_keys=True))
