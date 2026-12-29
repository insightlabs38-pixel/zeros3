"""Actual NARs, external XZ representation comparison, no native trust claim."""
import hashlib,json,pathlib,subprocess,sys,time
base=pathlib.Path(sys.argv[1]);d=base/'zs-xz-nar3774';d.mkdir(exist_ok=True)
source=json.load(open(pathlib.Path(__file__).parent.parent/'3559/out/result.json'))
cases=[source[0],source[3]]
sha=lambda b:hashlib.sha256(b).hexdigest()
rows=[]
for r in cases:
 raw=subprocess.check_output(['xz','-dc',r['path']]);assert len(raw)==r['raw'] and sha(raw)==r['raw_sha']
 for name,flags in [('plain',[]),('delta4',['--delta=dist=4']),('delta256',['--delta=dist=256']),('delta4delta17',['--delta=dist=4','--delta=dist=17']),('armdelta4',['--arm=start=4096','--delta=dist=4'])]:
  p=d/(r['name']+'-'+name+'.xz')
  wire=subprocess.check_output(['xz','-c','--threads=1','--block-size=4MiB','--check=crc64',*flags,'--lzma2=dict=64KiB'],input=raw)
  assert subprocess.check_output(['xz','-dc'],input=wire)==raw
  p.write_bytes(wire)
  rows.append(dict(source=r['name'],profile=name,path=str(p),raw=len(raw),raw_sha=sha(raw),wire=len(wire),wire_sha=sha(wire)))
print(json.dumps(rows,indent=2))
