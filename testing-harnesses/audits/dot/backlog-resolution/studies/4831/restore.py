import pathlib,sys,json,gzip,hashlib
here=pathlib.Path(__file__).parent;dst=pathlib.Path(sys.argv[1]);dst.mkdir(parents=True,exist_ok=True);sha=lambda p:hashlib.sha256(p).hexdigest()
for x in json.loads((here/'out/source.json').read_text())['files']:
 b=(here/'fixtures'/x['archive']).read_bytes();assert sha(b)==x['gzipSHA'];p=gzip.decompress(b);assert sha(p)==x['sourceSHA'] and len(p)==x['sourceBytes'];(dst/x['file']).write_bytes(p)
