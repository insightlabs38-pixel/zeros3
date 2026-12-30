import pathlib,sys,json,struct
p=pathlib.Path('studies/4798/reference.py').read_text();g={};exec(p[:p.index('\nroot=')],g);scan=g['scan'];varlena=g['varlena'];sha=g['sha'];root=pathlib.Path(sys.argv[1]);dest=pathlib.Path(sys.argv[2]);dest.mkdir(parents=True,exist_ok=True);out=[]
for a in json.load(open('studies/4801/out/reference.json')):
 s=root/a['codec'];base=(s/'base.bin').read_bytes();toast=(s/'toast.bin').read_bytes();assert sha(base)==a['baseSHA'] and sha(toast)==a['toastSHA'];tuples={};chunks={}
 for b,lp,th,q,n,off in scan(base):tuples[f'({b},{lp})']=(q,th)
 for b,lp,th,q,n,off in scan(toast):
  at=th['t_hoff'];vid,seq=struct.unpack_from('<Ii',q,at);raw,_=varlena(q,at+8);chunks.setdefault(vid,{})[seq]=raw
 for x in a['rows']:
  if x.get('codec') is None:continue
  q,th=tuples[x['ctid']];at=th['t_hoff']+8
  if x['mode']=='external-compressed':
   seq=chunks[x['pointer']['valueID']];wire=b''.join(seq[i] for i in range(len(seq)))
  elif x['mode']=='inline-compressed':
   at=(at+3)//4*4;size=struct.unpack_from('<I',q,at)[0]>>2;wire=q[at+4:at+size]
  else:raise ValueError(x['mode'])
  assert len(wire)==x['wireBytes'] and sha(wire)==x['wireSHA'];name=f"{a['codec']}-{x['key']}.bin";(dest/name).write_bytes(wire);out.append(dict(file=name,mode=x['mode'],codec=x['codec'],wireBytes=len(wire),wireSHA=x['wireSHA'],raw=x['raw'],sha=x['sha'],ranges=x['ranges']))
print(json.dumps(out,separators=(',',':')))
