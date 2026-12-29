import json,pathlib,sys,subprocess,hashlib
base=pathlib.Path(sys.argv[1]);dest=base/'zs-xz-paged3818';dest.mkdir(exist_ok=True)
study=pathlib.Path(__file__).resolve().parents[1]
rows=json.load(open(study/'3775/out/producers.json'));sha=lambda b:hashlib.sha256(b).hexdigest()
for r in rows:
    wire=pathlib.Path(r['path']).read_bytes()
    assert len(wire)==r['wire'] and sha(wire)==r['wire_sha'] and sha(subprocess.check_output(['xz','-dc'],input=wire))==r['raw_sha']
r=next(r for r in rows if r['name']=='empty-interleaved')
wire=pathlib.Path(r['path']).read_bytes();raw=subprocess.check_output(['xz','-dc'],input=wire)
empty=subprocess.check_output(['xz','-c','--threads=1','--check=crc64','--lzma2=dict=64KiB'],input=b'')
assert len(empty)==32
for name,pad in [('large-empty',0),('large-padded-empty',4)]:
    data=(empty+b'\0'*pad)*65536+wire
    assert subprocess.check_output(['xz','-dc'],input=data)==raw
    p=dest/(name+'.xz');p.write_bytes(data)
    rows.append(dict(name=name,path=str(p),wire=len(data),raw=len(raw),wire_sha=sha(data),raw_sha=sha(raw),many=65536+len(r['streams'])))
print(json.dumps(rows,indent=2))
