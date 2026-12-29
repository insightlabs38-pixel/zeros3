import hashlib,json,pathlib,subprocess,sys
base=pathlib.Path(sys.argv[1]);dest=base/'zs-xz-reverse3850';dest.mkdir(exist_ok=True)
study=pathlib.Path(__file__).resolve().parents[1];rows=json.load(open(study/'3818/out/producers.json'))+json.load(open(study/'3849/out/producers.json'));h=lambda b:hashlib.sha256(b).hexdigest()
empty=subprocess.check_output(['xz','-c','--threads=1','--check=crc64','--lzma2=dict=64KiB'],input=b'');assert len(empty)==32
for name in ['one-trailing','mixed-pad-holdout']:
 r=next(x for x in rows if x['name']==name);wire=pathlib.Path(r['path']).read_bytes();raw=subprocess.check_output(['xz','-dc'],input=wire);assert h(wire)==r['wire_sha'] and h(raw)==r['raw_sha']
 # Valid widely separated actual members with small verified runs on each side.
 data=(empty+b'\0'*4)*33+wire+empty*41+wire+empty*65
 assert subprocess.check_output(['xz','-dc'],input=data)==raw+raw
 p=dest/(name+'-alternating.xz');p.write_bytes(data);rows.append(dict(name=name+'-alternating',path=str(p),wire=len(data),raw=len(raw)*2,wire_sha=h(data),raw_sha=h(raw+raw),many=139+2*len(r['streams'])))
print(json.dumps(rows,indent=2))
