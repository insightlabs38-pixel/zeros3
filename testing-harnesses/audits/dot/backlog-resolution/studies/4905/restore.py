import pathlib,sys,json,gzip,hashlib
p=pathlib.Path(__file__).parent;d=pathlib.Path(sys.argv[1]);d.mkdir(parents=True,exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
for x in json.loads((p/'out/source.json').read_text())['files']:
 b=(p/'fixtures'/x['archive']).read_bytes();assert sha(b)==x['gzipSHA'];raw=gzip.decompress(b);assert sha(raw)==x['sourceSHA'] and len(raw)==x['sourceBytes'];q=d/x['file'];q.parent.mkdir(parents=True,exist_ok=True);q.write_bytes(raw)
