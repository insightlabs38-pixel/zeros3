import json,pathlib,hashlib,subprocess,sys
base=pathlib.Path(sys.argv[1]);d=base/'zs-xz-concat3775';d.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
rows=json.load(open(pathlib.Path(__file__).parent.parent/'3612/out/result.json'))
for r in rows:
 wire=pathlib.Path(r['path']).read_bytes()
 assert len(wire)==r['wire'] and sha(wire)==r['wire_sha'] and sha(subprocess.check_output(['xz','-dc'],input=wire))==r['raw_sha']
r=next(r for r in rows if r['name']=='empty-interleaved')
wire=pathlib.Path(r['path']).read_bytes();raw=subprocess.check_output(['xz','-dc'],input=wire)
empty=subprocess.check_output(['xz','-c','--threads=1','--check=crc64','--lzma2=dict=64KiB'],input=b'')
assert len(empty)==32
count=4096
for name,pad in [('dense-empty',0),('small-pad-empty',4)]:
 pack=(empty+b'\0'*pad)*count+wire
 assert subprocess.check_output(['xz','-dc'],input=pack)==raw
 path=d/(name+'.xz');path.write_bytes(pack)
 rows.append(dict(name=name,path=str(path),wire=len(pack),raw=len(raw),wire_sha=sha(pack),raw_sha=sha(raw),many=count+len(r['streams'])))
print(json.dumps(rows,indent=2))
