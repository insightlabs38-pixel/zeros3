"""External public-key-fixture signatures over exact native exported statement bytes.
No real operator keys, no provenance truth or production verification claim."""
import pathlib,sys,json,hashlib,base64
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives import serialization
root=pathlib.Path(sys.argv[1]);caps=root/'capsule'
record=(caps/'experiment.json').read_bytes();raw=(caps/'provenance.intoto.jsonl').read_bytes();binding=(root/'binding.json').read_bytes()
expected=json.loads(binding);h=lambda b:hashlib.sha256(b).hexdigest()
assert h(record)==expected['record_sha256'] and h(raw)==expected['statements_sha256']
lines=raw.splitlines();assert len(lines)==expected['statements']
keys=[Ed25519PrivateKey.from_private_bytes(hashlib.sha256(('ZeroS3 public research-only fixture 4983 '+str(i)).encode()).digest()) for i in range(2)]
def pae(t,b):
 t=t.encode();return b'DSSEv1 '+str(len(t)).encode()+b' '+t+b' '+str(len(b)).encode()+b' '+b
def make(t,b):
 return dict(payloadType=t,payload=base64.b64encode(b).decode(),signatures=[dict(keyid='test-'+str(i),sig=base64.b64encode(k.sign(pae(t,b))).decode()) for i,k in enumerate(keys)])
typ='application/vnd.in-toto+json'
settype='application/vnd.zeros3.experiment-attestation.v1+json'
envelopes=[make(typ,b) for b in lines]
envelopes.append(make(settype,binding))
for i,e in enumerate(envelopes):
 payload=base64.b64decode(e['payload'],validate=True);want=lines[i] if i<len(lines) else binding
 assert payload==want
 for k,s in zip(keys,e['signatures']):
  k.public_key().verify(base64.b64decode(s['sig'],validate=True),pae(e['payloadType'],payload))
(root/'detached-envelopes.jsonl').write_text(''.join(json.dumps(e,separators=(',',':'))+'\n' for e in envelopes))
(root/'public-test-keys.json').write_text(json.dumps([base64.b64encode(k.public_key().public_bytes(serialization.Encoding.Raw,serialization.PublicFormat.Raw)).decode() for k in keys]))
print(json.dumps(dict(statement_count=len(lines),set_manifest=True,record_sha256=h(record),statements_sha256=h(raw),binding_sha256=h(binding),signed_envelopes_sha256=h((root/'detached-envelopes.jsonl').read_bytes()),test_only=True,exact=True),sort_keys=True))
