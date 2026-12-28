import pathlib,base64,gzip,json,hashlib,sys
p=pathlib.Path(__file__).resolve().parent;m=json.loads((p/'oracle.json').read_text());data=b''
for x in m['parts']:
 b=base64.b64decode((p/x['file']).read_bytes());assert hashlib.sha256(b).hexdigest()==x['sha256'];data+=b
assert len(data)==m['compressed_bytes'] and hashlib.sha256(data).hexdigest()==m['compressed_sha'];raw=gzip.decompress(data);assert len(raw)==m['bytes'] and hashlib.sha256(raw).hexdigest()==m['sha256'];dest=pathlib.Path(sys.argv[1]);dest.parent.mkdir(parents=True,exist_ok=True)
if dest.exists():assert dest.read_bytes()==raw
else:dest.write_bytes(raw)
print(m['sha256'])
