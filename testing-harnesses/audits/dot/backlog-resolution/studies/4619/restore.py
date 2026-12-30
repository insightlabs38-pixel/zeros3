import pathlib,sys,json,hashlib,gzip,io
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);rows=[]
for q in json.load(open('studies/4619/out/result.json'))['rows']:
 z=b''.join(p.read_bytes() for p in sorted(pathlib.Path('studies/4619/fixtures').glob(f'ufs{q["version"]}.raw.gz.part-*')));assert hashlib.sha256(z).hexdigest()==q['gzipSHA'];p=root/q['file'];p.parent.mkdir(exist_ok=True);h=hashlib.sha256();size=0
 with gzip.open(io.BytesIO(z),'rb') as f,p.open('wb') as out:
  for b in iter(lambda:f.read(1<<20),b''):
   h.update(b);size+=len(b)
   if any(b):out.write(b)
   else:out.seek(len(b),1)
  out.truncate(size)
 assert size==q['sourceBytes'] and h.hexdigest()==q['sourceSHA'];rows.append(dict(file=q['file'],sourceSHA=h.hexdigest(),sourceBytes=size,gzipSHA=q['gzipSHA']))
print(json.dumps(rows,separators=(',',':')))
