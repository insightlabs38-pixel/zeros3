import pathlib,sys,json,random,statistics,math,collections
sys.path.insert(0,'studies/3064');from ifd import parse
root=pathlib.Path(sys.argv[1]);oracle=json.load(open('studies/3065/out/result.json'))+json.load(open('studies/3068/out/result.json'));rng=random.Random(3069)
def merged(spans,gap=0):
 out=[]
 for a,z in sorted(spans):
  if out and a<=out[-1][1]+gap:out[-1][1]=max(out[-1][1],z)
  else:out.append([a,z])
 return out

def counts(spans,gap=0):
 x=merged(spans,gap);return dict(requests=len(x),bytes=sum(z-a for a,z in x))
def clip(a,b,c,d):return a<d and b>c
out=[]
for f in oracle:
 p=root/f['file'];body=p.read_bytes();_,big,head,dirs=parse(body);by={(d['kind'],d['width'],d['height']):d for d in f['ifds']};meta=[(0,head)]
 for d in dirs:
  meta.append((d['offset'],d['offset']+d['ifd_bytes']))
  for tag in (254,256,257,258,259,262,266,277,284,317,322,323,324,325,339,330):
   if tag in d['tags']:
    t=d['tags'][tag];meta.append((t['offset'],t['offset']+t['length']))
 metadata={str(g):counts(meta,g) for g in (0,4096,16384,65536)};metadata['single_span']={'requests':1,'bytes':max(z for a,z in meta)};rows=[]
 for im in [x for x in f['ifds'] if not x['kind']&4]:
  mask=by[(im['kind']|4,im['width'],im['height'])];w,h=im['width'],im['height'];tw,th=im['tile_width'],im['tile_height'];assert tw==mask['tile_width'] and th==mask['tile_height'];queries=[];rng=random.Random(3069+w*1009+h)
  for sw,sh in [(min(w,16),min(h,16)),(min(w,128),min(h,128)),(min(w,256),min(h,128)),(min(w,512),min(h,512))]:
   for j in range(8):
    x=rng.randrange(w-sw+1);y=rng.randrange(h-sh+1);queries.append((x,y,sw,sh))
  queries.append((0,0,w,h))
  for x,y,sw,sh in queries:
   spans=[];selected=0;absent=0
   for d in (im,mask):
    for t in d['tiles']:
     tx,ty=t['x']*tw,t['y']*th
     if clip(x,x+sw,tx,tx+tw) and clip(y,y+sh,ty,ty+th):
      selected+=1
      if t.get('present') is False:absent+=1;continue
      a,z=t['byte_range'];spans.append((a-4,z+4) if f['cog'] else (a,z))
   a={str(g):counts(spans,g) for g in (0,4096,16384,65536)};rows.append(dict(level=[w,h],window=[x,y,sw,sh],physical_requested_blocks=selected,absent=absent,decoded_requested_bytes=sw*sh*5,ranges=a))
 out.append(dict(file=f['file'],file_bytes=len(body),metadata=metadata,queries=rows))
print(json.dumps(out,indent=2))
