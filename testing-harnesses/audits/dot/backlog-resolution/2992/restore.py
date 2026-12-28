import pathlib,sys,json,base64,hashlib
root=pathlib.Path(sys.argv[1]);dest=root/'zs-tiledb-schema2965/__fragments';m=json.loads(pathlib.Path(__file__).with_name('fixture.json').read_text())
for rel,f in m['files'].items():
 h=f['sha256'];b=(root/m['sources'][h]).read_bytes() if h in m['sources'] else base64.b64decode(m['new'][h]);assert len(b)==f['size'] and hashlib.sha256(b).hexdigest()==h
 p=dest/rel
 if p.exists():assert hashlib.sha256(p.read_bytes()).hexdigest()==h;continue
 p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(b)
print(len(m['files']),'exact source paths')
