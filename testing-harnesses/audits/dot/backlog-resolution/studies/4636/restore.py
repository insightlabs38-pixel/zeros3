import pathlib,sys,json,hashlib,gzip,shutil
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);q=json.load(open('studies/4636/out/result.json'));z=pathlib.Path('studies/4636/fixtures/source.btrfs.gz');assert hashlib.sha256(z.read_bytes()).hexdigest()==q['gzipSHA'];h=hashlib.sha256();n=0
with gzip.open(z,'rb') as f,(root/q['file']).open('wb') as o:
 for b in iter(lambda:f.read(1<<20),b''):
  h.update(b);n+=len(b)
  if any(b):o.write(b)
  else:o.seek(len(b),1)
 o.truncate(n)
assert n==q['sourceBytes'] and h.hexdigest()==q['sourceSHA']
print(json.dumps(dict(sourceSHA=h.hexdigest(),sourceBytes=n,gzipSHA=q['gzipSHA']),separators=(',',':')))
