import json,pathlib,hashlib,subprocess,sys
base=pathlib.Path(sys.argv[1]);original=base/'zs-squashfs3511/bcj3524';d=base/'zs-xz-stream3777';d.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
old=json.load(open(pathlib.Path(__file__).parent.parent/'3524/out/producer.json'))
rows=[]
for r in old['rows']:
 raw=(original/(r['name']+'.raw')).read_bytes();p=original/(r['name']+'.xz')
 assert len(raw)==r['size'] and sha(raw)==r['raw_sha']
 wire=p.read_bytes();assert subprocess.check_output(['xz','-dc'],input=wire)==raw
 rows.append(dict(name=r['name'],path=str(p),size=len(raw),wire_sha=sha(wire),raw_sha=sha(raw)))
raw=(original/'control-33.raw').read_bytes()
for name,flags in [('x86-delta',['--x86=start=4294967280','--delta=dist=4']),('delta-x86',['--delta=dist=4','--x86=start=4145']),('delta-x86-arm',['--delta=dist=17','--x86=start=4096','--arm=start=4096']),('x86-x86',['--x86=start=4096','--x86=start=4145'])]:
 wire=subprocess.check_output(['xz','-c','--threads=1','--block-size=8195','--check=sha256',*flags,'--lzma2=dict=64KiB'],input=raw)
 assert subprocess.check_output(['xz','-dc'],input=wire)==raw
 p=d/(name+'.xz');p.write_bytes(wire)
 rows.append(dict(name=name,path=str(p),size=len(raw),wire_sha=sha(wire),raw_sha=sha(raw)))
print(json.dumps(rows,indent=2))
