import pathlib,sys,json,hashlib,gzip
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);q=json.load(open('studies/4609/out/result.json'));p=pathlib.Path('studies/4609/fixtures/source.xfs.gz');assert hashlib.sha256(p.read_bytes()).hexdigest()==q['gzipSHA'];h=hashlib.sha256();size=0
with gzip.open(p,'rb') as f,(root/q['file']).open('wb') as out:
 for z in iter(lambda:f.read(1<<20),b''):
  h.update(z);size+=len(z)
  if any(z):out.write(z)
  else:out.seek(len(z),1)
 out.truncate(size)
assert h.hexdigest()==q['sourceSHA'] and size==q['sourceBytes']
print(json.dumps(dict(file=q['file'],sourceSHA=h.hexdigest(),sourceBytes=size,gzipSHA=q['gzipSHA']),separators=(',',':')))
