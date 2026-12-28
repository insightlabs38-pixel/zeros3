import pathlib,hashlib,json,base64,sys
root=pathlib.Path(sys.argv[1])/'zs-tiledb-schema-varcurrent2985';m=json.loads(pathlib.Path(__file__).with_name('fixture.json').read_text())
for rel,x in m.items():
 p=root/rel;b=base64.b64decode(x['base64']);assert hashlib.sha256(b).hexdigest()==x['sha256']
 if p.exists():assert hashlib.sha256(p.read_bytes()).hexdigest()==x['sha256'];continue
 p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(b)
print(len(m),'exact file paths')
