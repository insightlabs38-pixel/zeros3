import pathlib,sys,json,urllib.request as u,hashlib
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True,parents=True);rows=json.loads(pathlib.Path('/tmp/zs-resume/studies/1883/data/manifest.json').read_text())
requests=[(0,'Q5_0',22,150590816,244183392),(0,'Q4_K',144,276838496,279289952),(2,'Q4_K',144,61312960,63967168)]
out=[]
for i,name,w,off,end in requests:
 row=rows[i];n=min(end-off,2*1024*1024)//w*w;last=off+n-1
 with u.urlopen(u.Request(row['url'],headers={'Range':f'bytes={off}-{last}'}),timeout=60) as r:
  cr=r.headers.get('Content-Range');assert r.status==206 and cr==f'bytes {off}-{last}/{row["size"]}',(r.status,cr)
  b=r.read(n+1)
 assert len(b)==n
 fn=f'{i}-{name}.bin';(root/fn).write_bytes(b)
 out.append(dict(name=name,width=w,model=row['model'],url=row['url'],offset=off,length=n,total=row['size'],file=fn,sha256=hashlib.sha256(b).hexdigest(),range=cr))
 print(out[-1],flush=True)
(root/'manifest.json').write_text(json.dumps(out,indent=2)+'\n')
