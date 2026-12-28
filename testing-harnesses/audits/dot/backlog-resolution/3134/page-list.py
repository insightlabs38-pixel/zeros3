import pathlib,sys,json,struct,hashlib
exec(open('studies/3133/page-geometry.py').read().split('root=pathlib.Path(sys.argv[1])')[0])
root=pathlib.Path(sys.argv[1]);out=[]
for s in json.load(open('studies/3132/out/result.json')):
 b=(root/s['file']).read_bytes();assert sha(b)==s['wire_sha'];foot=struct.unpack('<I',b[-8:-4])[0];r=Compact(b[-8-foot:-8]);f=r.val(12);pages=[]
 for gi,rg in enumerate(f[4]):
  for ci,c in enumerate(rg[1]):
   off,n=c[4],c[5];q=Compact(b[off:off+n]);idx=q.val(12);assert q.i==n
   for loc in idx[1]:
    a,z=loc[1],loc[2];p=Compact(b[a:a+z]);head=p.val(12);assert p.i+head[3]==z
    pages.append(dict(offset=a,bytes=z,group=gi,column=ci,sha=sha(b[a:a+z])))
 out.append(dict(file=s['file'],wire_sha=s['wire_sha'],mode=s['mode'],group=s['group_size'],version=s['version'],pages=sorted(pages,key=lambda x:x['offset'])))
print(json.dumps(out,indent=2))
