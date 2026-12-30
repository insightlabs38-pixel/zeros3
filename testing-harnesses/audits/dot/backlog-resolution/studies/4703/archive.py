import pathlib,sys,json,hashlib,gzip
root=pathlib.Path(sys.argv[1]);target=pathlib.Path(__file__).with_name('fixtures');src=json.load(open('studies/4703/out/source.json'));seen={}
for r in src['rows']:
 for f in r['files']:
  b=(root/r['profile']/f['name']).read_bytes();h=hashlib.sha256(b).hexdigest();assert h==f['sha'] and len(b)==f['bytes'];g=gzip.compress(b,mtime=0,compresslevel=4);(target/(h+'.gz')).write_bytes(g);seen[h]=dict(sourceBytes=len(b),gzipBytes=len(g),gzipSHA=hashlib.sha256(g).hexdigest())
print(json.dumps(seen,sort_keys=True,separators=(',',':')))
