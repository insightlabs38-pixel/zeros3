import pathlib,sys,json,hashlib,gzip
dst=pathlib.Path(sys.argv[1]);dst.mkdir(exist_ok=True);target=pathlib.Path(__file__).with_name('fixtures');src=json.load(open('studies/4707/out/source.json'));seen=json.load(open('studies/4707/out/archive.json'))
for r in src['rows']:
 p=dst/r['profile'];p.mkdir(exist_ok=True)
 for f in r['files']:
  g=(target/(f['sha']+'.gz')).read_bytes();assert hashlib.sha256(g).hexdigest()==seen[f['sha']]['gzipSHA'];b=gzip.decompress(g);assert hashlib.sha256(b).hexdigest()==f['sha'] and len(b)==f['bytes'];(p/f['name']).write_bytes(b)
