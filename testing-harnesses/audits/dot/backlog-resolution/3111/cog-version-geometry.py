import pathlib,json,sys,hashlib
sys.path.insert(0,'studies/3064');from ifd import parse,sha
root=pathlib.Path(sys.argv[1]);out=[];rawmap={};fixed={};natural={};prior=None
for r in json.load(open('studies/3110/out/result.json')):
 b=(root/r['file']).read_bytes();assert sha(b)==r['wire_sha'];o,big,h,ds=parse(b);parts=[];blocks={};cur={}
 for d in ds:
  t=d['tags'];v=lambda k,default=None:t[k]['values'][0] if k in t else default
  role=(v(254,0),v(256),v(257));assert role not in cur;cur[role]=[]
  for j,(a,n) in enumerate(zip(t[324]['values'],t[325]['values'])):
   assert a>=4 and n>=4 and a+n+4<=len(b);assert b[a+n:a+n+4]==b[a+n-4:a+n]
   blocks[(role,j)]=(sha(b[a:a+n]),n);parts.append((a,a+n));cur[role].append((a,n))
 allparts=[];at=0
 for a,z in sorted(parts):
  assert at<=a
  if at<a:allparts.append(b[at:a])
  allparts.append(b[a:z]);at=z
 if at<len(b):allparts.append(b[at:])
 assert b''.join(allparts)==b
 for p in allparts:natural[sha(p)]=len(p)
 for a in range(0,len(b),65536):p=b[a:a+65536];fixed[sha(p)]=len(p)
 rawmap[sha(b)]=len(b)
 same=0;changed=[];shifted=0
 if prior:
  prev,pcoords=prior
  for k,x in blocks.items():
   if x==prev[k]:
    same+=1
    if cur[k[0]][k[1]][0]!=pcoords[k[0]][k[1]][0]:shifted+=1
   else:changed.append(dict(role=k[0],tile=k[1],old_bytes=prev[k][1],new_bytes=x[1]))
 out.append(dict(file=r['file'],blocks=len(blocks),unchanged=same,unchanged_shifted=shifted,changed=changed,cumulative_raw=sum(rawmap.values()),cumulative_fixed64k=sum(fixed.values()),cumulative_natural=sum(natural.values())))
 prior=(blocks,cur)
print(json.dumps(out,indent=2))
