import hashlib,json,pathlib,subprocess,sys
base=pathlib.Path(sys.argv[1]);dest=base/'zs-xz-scaled3849';dest.mkdir(exist_ok=True)
study=pathlib.Path(__file__).resolve().parents[1]
rows=json.load(open(study/'3818/out/producers.json'));r=next(x for x in rows if x['name']=='empty-interleaved')
wire=pathlib.Path(r['path']).read_bytes();raw=subprocess.check_output(['xz','-dc'],input=wire);h=lambda b:hashlib.sha256(b).hexdigest();assert h(wire)==r['wire_sha'] and h(raw)==r['raw_sha']
empty=subprocess.check_output(['xz','-c','--threads=1','--check=crc64','--lzma2=dict=64KiB'],input=b'');assert len(empty)==32
out=[]
for name,count,pad in [('quarter-million',262144,0),('quarter-million-padded',262144,4),('million',1048576,0)]:
 data=(empty+b'\0'*pad)*count+wire
 assert subprocess.check_output(['xz','-dc'],input=data)==raw
 p=dest/(name+'.xz');p.write_bytes(data);out.append(dict(name=name,path=str(p),wire=len(data),raw=len(raw),wire_sha=h(data),raw_sha=h(raw),many=count+len(r['streams'])))
print(json.dumps(out,indent=2))
