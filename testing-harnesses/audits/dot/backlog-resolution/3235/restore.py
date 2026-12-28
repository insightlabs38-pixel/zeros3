import gzip,hashlib,json,os,pathlib,shutil,sys
rows=[json.loads(x) for x in pathlib.Path('studies/3235/out/packed.jsonl').read_text().splitlines()]
for r in rows:
 p=pathlib.Path(r['original']);q=pathlib.Path(r['packed'])
 if len(sys.argv)>1 and str(p) not in sys.argv[1:]:continue
 if p.exists():assert hashlib.sha256(p.read_bytes()).hexdigest()==r['sha256'];continue
 tmp=p.with_name(p.name+'.restore')
 with gzip.open(q,'rb') as f,tmp.open('wb') as out:shutil.copyfileobj(f,out,1024*1024)
 assert tmp.stat().st_size==r['bytes'] and hashlib.sha256(tmp.read_bytes()).hexdigest()==r['sha256']
 os.chmod(tmp,r['mode']);os.utime(tmp,ns=(r['mtime_ns'],r['mtime_ns']));os.replace(tmp,p)
