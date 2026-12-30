import pathlib,sys,json,gzip,hashlib
root=pathlib.Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True);src=pathlib.Path(__file__).with_name('fixtures');sha=lambda b:hashlib.sha256(b).hexdigest()
for a in json.load(open('studies/4792/out/source.json')):
 d=root/a['stage'];d.mkdir(exist_ok=True)
 for f in a['files']:
  g=(src/f['archive']).read_bytes();assert sha(g)==f['gzipSHA'] and len(g)==f['gzipBytes'];b=gzip.decompress(g);assert sha(b)==f['sourceSHA'] and len(b)==f['sourceBytes'];(d/f['file']).write_bytes(b)
