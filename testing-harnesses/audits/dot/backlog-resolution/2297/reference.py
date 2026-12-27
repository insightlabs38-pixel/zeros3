# Narrow reference for actual cell-centred 1/2/3-D, little-endian IEEE64
# Castro fixtures; not a general AMReX parser or scientific interpolation.
from pathlib import Path
import tarfile,re,hashlib,subprocess,struct,itertools,sys,json
import numpy as np
def sha(x):return hashlib.sha256(x).hexdigest()
def zs(x):return subprocess.run(['zstd','-q','-5','-c'],input=x,check=True,stdout=subprocess.PIPE).stdout
def unzip(x):return subprocess.run(['zstd','-q','-d','-c'],input=x,check=True,stdout=subprocess.PIPE).stdout
def shuffle(a):return np.frombuffer(a,dtype=np.uint8).reshape(-1,8).T.copy().tobytes()
def unshuffle(a):return np.frombuffer(a,dtype=np.uint8).reshape(8,-1).T.copy().tobytes()
def index(lo,hi):
 shape=tuple(b-a+1 for a,b in zip(lo,hi))
 return shape,list(tuple(reversed(q)) for q in itertools.product(*(range(a,b+1) for a,b in reversed(list(zip(lo,hi))))))
def parse(p):
 with tarfile.open(p) as t:
  fs={m.name:t.extractfile(m).read() for m in t if m.isfile()}
 h=next(x for x in fs if x.endswith('/Header') and fs[x].startswith(b"HyperCLaw-V1.1\n"))
 lines=fs[h].decode().splitlines();assert lines[0]=='HyperCLaw-V1.1'
 n=int(lines[1]);fields=lines[2:n+2];dim=int(lines[n+2]);finest=int(lines[n+4]);ratios=list(map(int,lines[n+7].split()))
 assert dim in (1,2,3) and len(ratios)==finest and all(x==2 for x in ratios)
 root=h.rsplit('/',1)[0];blocks={};rawfiles={};headers={};coverage={}
 for lev in range(finest+1):
  path=f'{root}/Level_{lev}/Cell_H';txt=fs[path].decode();assert int(txt.splitlines()[2])==n
  # Catalog offsets are explicit; confirm actual FAB header shape/end.
  loc=re.findall(r'FabOnDisk: (Cell_D_[0-9]+) (\d+)',txt)
  geom=re.findall(r'^\(\(([-\d,]+)\) \(([-\d,]+)\) \(([-\d,]+)\)\)$',txt,re.M)
  assert len(loc)==len(geom)>0
  for i,((fn,off),(a,b,typ)) in enumerate(zip(loc,geom)):
   lo=tuple(map(int,a.split(',')));hi=tuple(map(int,b.split(',')));assert len(lo)==len(hi)==dim and set(map(int,typ.split(',')))=={0}
   shape,pts=index(lo,hi);npix=int(np.prod(shape));fn=f'{root}/Level_{lev}/{fn}';off=int(off)
   data=fs[fn];end=data.index(b'\n',off)+1;head=data[off:end]
   expect=f'FAB ((8, (64 11 52 0 1 12 0 1023)),(8, (8 7 6 5 4 3 2 1)))(({a}) ({b}) ({typ})) {n}\n'.encode()
   assert head==expect,(head,expect)
   stop=end+n*npix*8;assert stop<=len(data)
   rawfiles[fn]=data;headers[(lev,i)]=(fn,off,end,stop,head)
   coverage.setdefault(fn,[]).append((off,stop))
   for field in range(n):
    raw=data[end+field*npix*8:end+(field+1)*npix*8]
    blocks[(lev,i,field)]={'lo':lo,'hi':hi,'pts':pts,'raw':raw,'bits':np.frombuffer(raw,dtype='<u8')}
 for fn,ranges in coverage.items():
  ranges.sort();assert ranges[0][0]==0 and ranges[-1][1]==len(rawfiles[fn])
  assert all(a[1]==b[0] for a,b in zip(ranges,ranges[1:]))
 return fields,ratios,blocks,rawfiles,headers,fs
def assess(p):
 fields,ratios,blocks,rawfiles,headers,fs=parse(p)
 planes={}
 for key,b in blocks.items():
  lev,i,f=key;plane=planes.setdefault((lev,f),{})
  for k,xy in enumerate(b['pts']):
   assert xy not in plane;plane[xy]=(key,k)
 forms={};records=[]
 for key,b in sorted(blocks.items()):
  lev,i,f=key;raw=b['raw']
  # Same frame and digest accounting for all variants; one dependency digest
  # per unique parent frame, plus mode byte and exact decoded SHA/len.
  choices={'raw':(zs(raw),()),'shuffle':(zs(shuffle(raw)),())}
  if lev:
   r=ratios[lev-1];parent=planes[(lev-1,f)]
   matches=[parent.get(tuple(x//r for x in pt)) for pt in b['pts']]
   if all(x is not None for x in matches):
    deps=tuple(sorted(set(x[0] for x in matches)))
    pred=np.array([blocks[k]['bits'][j] for k,j in matches],dtype='<u8')
    resid=np.bitwise_xor(b['bits'],pred).tobytes()
    choices['parent-xor']=(zs(shuffle(resid)),deps)
  def cost(q):return len(q[0])+37+32*len(q[1])
  winner=min(choices,key=lambda k:(cost(choices[k]),k));forms[key]=(winner,*choices[winner])
  records.append({'key':key,'field':fields[f],'shape':[b-a+1 for a,b in zip(b['lo'],b['hi'])],'raw_bytes':len(raw),'choices':{k:cost(x) for k,x in choices.items()},'chosen':winner})
 decoded={}
 def restore(key):
  if key in decoded:return decoded[key]
  mode,wire,deps=forms[key];b=blocks[key];out=unzip(wire)
  if mode!='raw':out=unshuffle(out)
  if mode=='parent-xor':
   lev,_,f=key;ratio=ratios[lev-1];parent=planes[(lev-1,f)]
   matches=[parent[tuple(x//ratio for x in pt)] for pt in b['pts']]
   assert tuple(sorted(set(k for k,j in matches)))==deps
   pred=np.array([np.frombuffer(restore(k),dtype='<u8')[j] for k,j in matches],dtype='<u8')
   out=np.bitwise_xor(np.frombuffer(out,dtype='<u8'),pred).tobytes()
  assert out==b['raw'];decoded[key]=out;return out
 result={fn:bytearray(len(x)) for fn,x in rawfiles.items()}
 for (lev,i),(fn,off,end,stop,h) in headers.items():
  data=h+b''.join(restore((lev,i,f)) for f in range(len(fields)))
  assert len(data)==stop-off;result[fn][off:stop]=data
 assert all(bytes(result[k])==v for k,v in rawfiles.items())
 def selected(key,seen):
  if key in seen:return 0
  seen.add(key);mode,wire,deps=forms[key]
  return len(wire)+37+32*len(deps)+sum(selected(k,seen) for k in deps)
 for rec in records:
  k=tuple(rec['key']);rec['selected_cold_bytes']=selected(k,set())
 default=sum(x['choices']['raw'] for x in records)
 standalone=sum(min(x['choices']['raw'],x['choices']['shuffle']) for x in records)
 adaptive=sum(x['choices'][x['chosen']] for x in records)
 q=[x for x in records if x['key'][0]>0];worst=max((x['selected_cold_bytes']/min(x['choices']['raw'],x['choices']['shuffle']) for x in q),default=None)
 # Other catalog/particle files are exact unchanged controls, not counted in
 # transformed substream economics. Whole compressed files are stronger size
 # baseline but do not offer per-field access.
 print(json.dumps({'fixture':p.name,'fixture_sha':sha(p.read_bytes()),'fields':len(fields),'field_planes':len(records),'levels':1+max(k[0] for k in blocks),'native_cell_files':len(rawfiles),'native_cell_bytes':sum(map(len,rawfiles.values())),'whole_zstd':sum(len(zs(x)) for x in rawfiles.values()),'raw_field_frames_charged':default,'independent_best_frames_charged':standalone,'adaptive_frames_charged':adaptive,'parent_choices':sum(x['chosen']=='parent-xor' for x in records),'worst_isolated_fine_cold_ratio':worst,'fine_selected_bytes_total':sum(x['selected_cold_bytes'] for x in q),'fine_independent_bytes_total':sum(min(x['choices']['raw'],x['choices']['shuffle']) for x in q),'all_cell_file_sha':{k:sha(v) for k,v in rawfiles.items()},'untouched_other_member_bytes':sum(len(x) for k,x in fs.items() if k not in rawfiles),'records':records},sort_keys=True))
for p in sorted(Path(sys.argv[1]).glob('*.tar.gz')):assess(p)
