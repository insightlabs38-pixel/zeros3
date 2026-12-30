import pathlib,sys,json,hashlib,gzip
root=pathlib.Path(sys.argv[1]);target=pathlib.Path(__file__).with_name('fixtures');r=json.load(open('studies/4717/out/source.json'));out=[]
for x in r['rows']:
 b=(root/x['file']).read_bytes();assert len(b)==x['sourceBytes'] and hashlib.sha256(b).hexdigest()==x['sourceSHA'];g=gzip.compress(b,mtime=0,compresslevel=4);parts=[]
 for i,at in enumerate(range(0,len(g),700*1024)):
  p=target/(x['profile']+f'.gz.{i:03}');p.write_bytes(g[at:at+700*1024]);parts.append(dict(name=p.name,sha=hashlib.sha256(p.read_bytes()).hexdigest(),bytes=p.stat().st_size))
 out.append(dict(profile=x['profile'],file=x['file'],sourceSHA=x['sourceSHA'],sourceBytes=len(b),gzipSHA=hashlib.sha256(g).hexdigest(),gzipBytes=len(g),parts=parts))
print(json.dumps(out,separators=(',',':')))
