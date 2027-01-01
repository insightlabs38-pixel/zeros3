"""Research-only DSSE interoperability fixture. Keys are public deterministic test vectors,
not real operator credentials. Statements assert only fixture bytes and test context."""
import json,pathlib,hashlib,base64,sys
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives import serialization
out=pathlib.Path(sys.argv[1]);out.mkdir(parents=True,exist_ok=True)
def sha(b):return hashlib.sha256(b).hexdigest()
def b64(b):return base64.b64encode(b).decode()
def key(i):return Ed25519PrivateKey.from_private_bytes(hashlib.sha256(('ZeroS3 public research-only fixture 4983 '+str(i)).encode()).digest())
ks=[key(i) for i in range(3)]
pub=[k.public_key().public_bytes(serialization.Encoding.Raw,serialization.PublicFormat.Raw) for k in ks]
typ='application/vnd.in-toto+json'
def pae(t,b):
 t=t.encode();return b'DSSEv1 '+str(len(t)).encode()+b' '+t+b' '+str(len(b)).encode()+b' '+b
def envelope(body,which):
 return dict(payloadType=typ,payload=b64(body),signatures=[dict(keyid='test-'+str(i),sig=b64(ks[i].sign(pae(typ,body)))) for i in which])
parts=[]
for f in sorted(pathlib.Path('fixtures/tar4973').glob('*.tar.xz')):
 p=f.read_bytes()
 st=dict(_type='https://in-toto.io/Statement/v1',subject=[dict(name=f.name,digest={'sha256':sha(p)})],predicateType='https://slsa.dev/provenance/v1',predicate=dict(buildDefinition=dict(buildType='urn:zeros3:research-fixture:4983',externalParameters={'purpose':'cross-language byte-signature test; not upstream build attestation'},resolvedDependencies=[dict(uri='https://www.python.org/ftp/python/',digest={'sha256':sha(p)})]),runDetails={'builder':{'id':'urn:zeros3:public-test-key-only'}}))
 parts.append(json.dumps(st,sort_keys=True,separators=(',',':')).encode())
assert len(parts)==3
(out/'expected.jsonl').write_bytes(b'\n'.join(parts)+b'\n')
(out/'python-envelopes.jsonl').write_text(''.join(json.dumps(envelope(p,[0,1]),separators=(',',':'))+'\n' for p in parts))
(out/'trust.json').write_text(json.dumps([b64(x) for x in pub[:2]],separators=(',',':')))
(out/'test-untrusted.pub').write_text(b64(pub[2]))
print(json.dumps(dict(statements=len(parts),expected_sha256=sha((out/'expected.jsonl').read_bytes()),source=[sha(x) for x in parts],python_envelopes_sha256=sha((out/'python-envelopes.jsonl').read_bytes()),test_only=True),sort_keys=True))
