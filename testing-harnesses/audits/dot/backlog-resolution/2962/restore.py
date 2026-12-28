import pathlib,json,hashlib,base64,sys
root=pathlib.Path(sys.argv[1]);m=json.loads(pathlib.Path(__file__).with_name('metadata-fixtures.json').read_text())
for rel,record in m.items():
 p=root/rel;b=base64.b64decode(record['base64']);assert hashlib.sha256(b).hexdigest()==record['sha256']
 if p.exists():assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==record['sha256'];continue
 p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(b)
print(len(m),'exact paths')
