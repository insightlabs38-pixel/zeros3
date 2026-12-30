import pathlib,sys,json,hashlib,gzip
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);q=json.load(open('studies/4641/out/result.json'));rows=[]
for x in q['images']:
 z=pathlib.Path('studies/4641/fixtures')/(x['file']+'.gz');assert hashlib.sha256(z.read_bytes()).hexdigest()==x['gzipSHA'];h=hashlib.sha256();n=0
 with gzip.open(z,'rb') as f,(root/x['file']).open('wb') as o:
  for b in iter(lambda:f.read(1<<20),b''):
   h.update(b);n+=len(b)
   if any(b):o.write(b)
   else:o.seek(len(b),1)
  o.truncate(n)
 assert n==x['bytes'] and h.hexdigest()==x['sha'];rows.append(dict(file=x['file'],sha=h.hexdigest(),bytes=n,gzipSHA=x['gzipSHA']))
print(json.dumps(rows,separators=(',',':')))
