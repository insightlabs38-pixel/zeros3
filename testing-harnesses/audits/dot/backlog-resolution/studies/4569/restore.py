import pathlib,sys,json,hashlib,gzip
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest();rows=[]
for q in json.load(open('studies/4566/out/result.json'))['rows']:
 source=pathlib.Path('studies/4566/fixtures')/(q['feature']+'.f2fs.gz');assert sha(source.read_bytes())==q['gzipSHA'];p=root/q['file'];p.parent.mkdir(exist_ok=True);h=hashlib.sha256();n=0
 with gzip.open(source,'rb') as f,p.open('wb') as o:
  while True:
   z=f.read(65536)
   if not z:break
   h.update(z);n+=len(z)
   if any(z):o.write(z)
   else:o.seek(len(z),1)
  o.truncate(n)
 assert n==q['fileBytes'] and h.hexdigest()==q['fileSHA'];rows.append(dict(file=q['file'],bytes=n,sha=q['fileSHA']))
print(json.dumps(rows,separators=(',',':')))
