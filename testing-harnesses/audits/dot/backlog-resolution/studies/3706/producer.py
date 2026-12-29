import pathlib,sys,subprocess,json,hashlib
base=pathlib.Path(sys.argv[1]);root=base/'zs-xz-chain3705';d=base/'zs-xz-chain3706';d.mkdir(exist_ok=True)
refs=json.load(open(pathlib.Path(__file__).parent.parent/'3703/out/result.json'));rows=[]
for i,r in enumerate(refs):
 raw=(root/(r['source']+'.raw')).read_bytes();flags=[f'--delta=dist={v}' if x=='delta' else f'--{x}=start={v}' for x,v in r['filters']]
 wire=subprocess.check_output(['xz','-c','--threads=1','--check=crc64',*flags,'--lzma2=dict=64KiB'],input=raw)
 assert hashlib.sha256(wire).hexdigest()==r['wire_sha'] and hashlib.sha256(raw).hexdigest()==r['source_sha']
 p=d/f'case{i:02}.xz';p.write_bytes(wire);rows.append(dict(name=f'chain{i}',path=str(p),size=len(raw),wire_sha=r['wire_sha'],raw_sha=r['source_sha']))
raw=(root/'go-owner.raw').read_bytes()
for name,flags in [('x86',['--x86']),('delta',['--delta=dist=4']),('plain',[])]:
 wire=subprocess.check_output(['xz','-c','--threads=1','--check=crc64',*flags,'--lzma2=dict=64KiB'],input=raw)
 assert subprocess.check_output(['xz','-dc'],input=wire)==raw;p=d/(name+'.xz');p.write_bytes(wire)
 rows.append(dict(name=name,path=str(p),size=len(raw),wire_sha=hashlib.sha256(wire).hexdigest(),raw_sha=hashlib.sha256(raw).hexdigest()))
for r in json.load(open(pathlib.Path(__file__).parent.parent/'3702/out/producers.json')):rows.append(r)
print(json.dumps(rows,indent=2))
