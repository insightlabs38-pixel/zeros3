import pathlib,sys,json
sys.path.insert(0,'studies/3064');from ifd import parse,sha
base=pathlib.Path(sys.argv[1]);paths=list((base/'zs-cog3062').glob('*.tif'))+list((base/'zs-tiff-layout3076').glob('*.tif'))+[base/'zs-cog-multipart3084'/'multipart-cog.tif'];out=[]
for f in sorted(paths):
 b=f.read_bytes();order,big,head,ifs=parse(b);needed=head;span=[];tiled=True
 for d in ifs:
  t=d['tags'];needed=max(needed,d['offset']+d['ifd_bytes']);
  for k in [256,257,277,284,322,323,324,325,330]:
   if k in t:needed=max(needed,t[k]['offset']+t[k]['length'])
  if 324 not in t or 325 not in t:tiled=False;continue
  for a,n in zip(t[324]['values'],t[325]['values']):
   assert (a==0)==(n==0)
   if n:assert a+n<=len(b);span.append((a,a+n))
 spans=sorted(span);first=spans[0][0] if spans else None;compatible=tiled and needed<=first and needed<=65536 and all(x[1]<=y[0] for x,y in zip(spans,spans[1:]));
 # A minimal-prefix proof is format-geometry evidence only; the independent
 # full pixel oracle comes from prior producer/decode studies.
 out.append(dict(file=f.name,root=f.parent.name,wire=len(b),sha=sha(b),order=order,bigtiff=big,tiled=tiled,ifds=len(ifs),required_prefix_bytes=needed,first_payload=first,present_blocks=len(spans),compatible_64k_prefix=compatible,large_payload_spans=sum(z-a>=4096 for a,z in spans),physical_spans=spans))
print(json.dumps(out,indent=2))
