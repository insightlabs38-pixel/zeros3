import pathlib,sys,json,gzip,hashlib
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);target=pathlib.Path(__file__).with_name('fixtures')
for a in json.load(open('studies/4721/out/archive.json')):
 g=(target/a['gzip']).read_bytes();assert hashlib.sha256(g).hexdigest()==a['gzipSHA'];b=gzip.decompress(g);assert hashlib.sha256(b).hexdigest()==a['sourceSHA'] and len(b)==a['sourceBytes'];(root/(a['label']+'.duckdb')).write_bytes(b)
