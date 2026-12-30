import pathlib,sys,json,gzip,hashlib
here=pathlib.Path(__file__).parent; dst=pathlib.Path(sys.argv[1]); sha=lambda b:hashlib.sha256(b).hexdigest()
for a in json.loads((here/'out/source.json').read_text()):
 d=dst/a['codec'];d.mkdir(parents=True,exist_ok=True)
 for x in a['files']:
  b=(here/'fixtures'/x['archive']).read_bytes();assert sha(b)==x['gzipSHA'];raw=gzip.decompress(b);assert sha(raw)==x['sourceSHA'] and len(raw)==x['sourceBytes'];(d/x['file']).write_bytes(raw)
