"""Complex shared-coordinate holdout without same-matrix shifted-value correlation."""
import pathlib,sys,json,hashlib,struct,collections,importlib.util,io
import numpy as np,scipy.io as sio
d=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('raw4989',d/'4989/codec-reference.py');ref=importlib.util.module_from_spec(spec);spec.loader.exec_module(ref)
root=pathlib.Path(sys.argv[1]);tf=pathlib.Path(sys.argv[2])
manifest=json.load(open('studies/3358/out/source.json'))
for a in json.load(open('studies/4946/out/source.json')):
 if a['mode']!='skew-symmetric' or not (a['name'].startswith('kos-f32') or a['name'].startswith('nips-f64')):continue
 b=(root/a['file']).read_bytes();assert hashlib.sha256(b).hexdigest()==a['wireSHA'];m=sio.mmread(io.BytesIO(b)).tocoo();ix=np.lexsort((m.col,m.row));r,c=m.row[ix],m.col[ix];w=a['width'];bits=m.data[ix].astype('<f'+str(w)).view('<u'+str(w))
 h=hashlib.sha256(b'ZeroS3 sparse float bits v1\0'+struct.pack('<QQQ',a['rows'],a['dim'],w))
 for rr,cc,v in zip(r,c,bits):h.update(struct.pack('<QQQ',int(rr),int(cc),int(v)))
 assert h.hexdigest()==a['sourceSHA']
 target='nips' if a['name'].startswith('kos') else 'kos';mode='f'+str(w*8)
 src=next(x for x in manifest if x['corpus']==target and x['mode']==mode);f=src['files'][0];raw=(tf/f['file']).read_bytes();assert hashlib.sha256(raw).hexdigest()==f['sha']
 rows,dim,width=struct.unpack_from('<III',raw);assert width==w
 at=12;vv=[]
 for _ in range(rows):
  k=struct.unpack_from('<I',raw,at)[0];at+=4
  for _ in range(k):at+=4;vv.append(int.from_bytes(raw[at:at+w],'little'));at+=w
 assert at==len(raw)
 other=np.array(vv,dtype='<u'+str(w))
 for order in ('other_source_order','other_source_permutation'):
  lane=other.copy()
  if order.endswith('permutation'):np.random.default_rng(4991).shuffle(lane)
  imag=np.resize(lane,len(bits))
  for span in (8,64,512):
   groups=collections.defaultdict(list)
   for rr,cc,x,y in zip(r,c,bits,imag):groups[int(rr)//span].append((int(rr),int(cc),int(x),int(y)))
   totals=collections.Counter();wires=collections.Counter();refs=collections.defaultdict(dict)
   for group,rs in groups.items():
    by=collections.defaultdict(list)
    for rr,cc,x,y in rs:by[rr].append((cc,x,y))
    co=bytearray();a1=bytearray();a2=bytearray();pair=bytearray();prev=None
    for rr,vs in sorted(by.items()):
     co+=ref.uv(rr%span+1 if prev is None else rr-prev)+ref.uv(len(vs));prev=rr;last=None
     for cc,x,y in vs:
      co+=ref.uv(cc+1 if last is None else cc-last);last=cc
      xx=x.to_bytes(w,'little');yy=y.to_bytes(w,'little');a1+=xx;a2+=yy;pair+=xx+yy
    modes={'separate':tuple(sum(x) for x in zip(ref.frame(co,len(by),a1,w),ref.frame(co,len(by),a2,w))),
           'shared_interleaved':ref.frame(co,len(by),pair,2*w),
           'shared_planar':ref.frame(co,len(by),a1+a2,w)}
    # Explicit independent component reconstruction from interleaved bytes.
    assert b''.join(pair[i:i+w] for i in range(0,len(pair),2*w))==a1
    assert b''.join(pair[i+w:i+2*w] for i in range(0,len(pair),2*w))==a2
    for name,(rb,wb) in modes.items():totals[name]+=rb;wires[name]+=wb;refs[name][group]=wb
   chosen={int(i*7919)%a['rows']//span for i in range(32)}
   for name in sorted(totals):
    print(json.dumps(dict(matrix=a['name'],other_source=target,other_source_sha=f['sha'],order=order,span=span,mode=name,raw_bytes=totals[name],external_wire_bytes=wires[name],sample32_external_bytes=sum(refs[name].get(g,0) for g in chosen),exact=True),sort_keys=True),flush=True)
