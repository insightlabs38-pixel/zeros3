import pathlib,sys,subprocess,json,hashlib
base=pathlib.Path(sys.argv[1]);d=base/'zs-xz-stream3771';d.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
rows=json.load(open(pathlib.Path(__file__).parent.parent/'3706/out/producers.json'))[:33]
for r in rows:
 p=pathlib.Path(r['path']);wire=p.read_bytes()
 assert sha(wire)==r['wire_sha']
 assert sha(subprocess.check_output(['xz','-dc'],input=wire))==r['raw_sha']
raw=(pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes()[:3145731])
for name,check,flags in [
 ('multi-none','none',['--delta=dist=256','--arm=start=4096','--delta=dist=17']),
 ('multi-crc32','crc32',['--powerpc=start=4294963200','--delta=dist=4']),
 ('multi-crc64','crc64',['--delta=dist=4','--arm=start=4096','--powerpc=start=4294963200']),
 ('multi-sha256','sha256',['--delta=dist=1','--delta=dist=256'])]:
 wire=subprocess.check_output(['xz','-c','--threads=1','--block-size=262147',f'--check={check}',*flags,'--lzma2=dict=64KiB'],input=raw)
 assert subprocess.check_output(['xz','-dc'],input=wire)==raw
 p=d/(name+'.xz');p.write_bytes(wire)
 rows.append(dict(name=name,path=str(p),size=len(raw),wire_sha=sha(wire),raw_sha=sha(raw)))
print(json.dumps(rows,indent=2))
