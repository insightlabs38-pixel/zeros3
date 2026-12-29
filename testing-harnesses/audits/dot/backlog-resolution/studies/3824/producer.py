import json,pathlib,sys,subprocess,hashlib
base=pathlib.Path(sys.argv[1]);dest=base/'zs-xz-compact3824';dest.mkdir(exist_ok=True)
study=pathlib.Path(__file__).resolve().parents[1];rows=json.load(open(study/'3818/out/producers.json'));sha=lambda b:hashlib.sha256(b).hexdigest()
r=next(r for r in rows if r['name']=='empty-interleaved');wire=pathlib.Path(r['path']).read_bytes()
raw=subprocess.check_output(['xz','-dc'],input=wire);assert sha(raw)==r['raw_sha']
empty=subprocess.check_output(['xz','-c','--threads=1','--check=crc64','--lzma2=dict=64KiB'],input=b'')
for count in (125,126):
 data=(empty+b'\0'*4)*count+wire;assert subprocess.check_output(['xz','-dc'],input=data)==raw
 name='threshold-'+str(count+len(r['streams']))
 p=dest/(name+'.xz');p.write_bytes(data)
 rows.append(dict(name=name,path=str(p),wire=len(data),raw=len(raw),wire_sha=sha(data),raw_sha=sha(raw),many=count+len(r['streams'])))
print(json.dumps(rows,indent=2))
