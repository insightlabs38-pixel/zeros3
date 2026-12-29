"""Actual explicit sparse-possession representation, not native volume wire."""
import pathlib,sys,json,hashlib,zlib
source=pathlib.Path(sys.argv[1]);pin=json.load(open(sys.argv[2]));out=pathlib.Path(sys.argv[3]);out.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
p={x['stage']:x for x in pin['stages']};names=['base','left-checkpoint','right-checkpoint'];raw={}
for stage in names:
 raw[stage]={}
 for x in p[stage]['files']:
  b=(source/stage/x['name']).read_bytes();assert len(b)==x['size'] and sha(b)==x['sha'];raw[stage][x['name']]=b
block=16384
chunks=lambda b:[b[i:i+block]for i in range(0,len(b),block)]
base={f:chunks(v)for f,v in raw['base'].items()}
targets={s:{f:chunks(v)for f,v in raw[s].items()}for s in names[1:]}
edits={s:{(f,i):v for f,ps in target.items()for i,v in enumerate(ps)if i>=len(base.get(f,[]))or v!=base[f][i]}for s,target in targets.items()}
unknown={(f,i)for f,ps in base.items()for i,v in enumerate(ps)if all(i>=len(t.get(f,[]))or(f,i)in edits[s]for s,t in targets.items())}
rows=[]
for mode in ('full','selected'):
 d=out/mode;d.mkdir(exist_ok=True);manifest=dict(block=block,mode=mode,parent={},targets={},unknown=[])
 files=[]
 def frame(name,b):
  wire=zlib.compress(b,3);(d/name).write_bytes(wire);files.append(dict(path=name,size=len(wire),sha=sha(wire)))
  return dict(path=name,length=len(b),sha=sha(b),wire_sha=sha(wire))
 for f,ps in base.items():
  known={}
  for i,v in enumerate(ps):
   if mode=='selected'and(f,i)in unknown:manifest['unknown'].append([f,i]);continue
   known[str(i)]=frame(f'p-{f}-{i:04}',v)
  manifest['parent'][f]=dict(size=len(raw['base'][f]),known=known)
 for s,target in targets.items():
  fs={}
  for f,ps in target.items():
   changed={}
   for i,v in enumerate(ps):
    if(f,i)in edits[s]:changed[str(i)]=frame(f'{s}-{f}-{i:04}',v)
   fs[f]=dict(size=len(raw[s][f]),sha=sha(raw[s][f]),edits=changed)
  manifest['targets'][s]=fs
 mb=json.dumps(manifest,separators=(',',':'),sort_keys=True).encode();(d/'manifest.json').write_bytes(mb);files.append(dict(path='manifest.json',size=len(mb),sha=sha(mb)))
 rows.append(dict(mode=mode,files=files,wire=sum(x['size']for x in files),unknown=len(manifest['unknown'])))
print(json.dumps(rows,separators=(',',':'),sort_keys=True))
