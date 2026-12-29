import hashlib,json,lzma,pathlib,subprocess,sys
base=pathlib.Path(sys.argv[1]);dest=base/'zs-xz-nonempty3851';dest.mkdir(exist_ok=True);study=pathlib.Path(__file__).resolve().parents[1]
rows=json.load(open(study/'3850/out/producers.json'));h=lambda b:hashlib.sha256(b).hexdigest();src=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert h(src)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
for name,n,mixed in [('actual-small-nonempty',4096,False),('actual-mixed-nonempty',1024,True)]:
 wires=[];payloads=[];sizes=[]
 for i in range(n):
  size=4096 if mixed and i%16==15 else (64,96,128,192)[i%4];off=(i*7919+17)%(len(src)-size);b=src[off:off+size];w=lzma.compress(b,format=lzma.FORMAT_XZ,check=lzma.CHECK_CRC64,filters=[dict(id=lzma.FILTER_LZMA2,dict_size=65536)]);pad=b'\0'*4 if i%7==0 else b'';wires.append(w+pad);payloads.append(b);sizes.append(len(w)+len(pad))
 wire=b''.join(wires);raw=b''.join(payloads);assert subprocess.check_output(['xz','-dc'],input=wire)==raw;p=dest/(name+'.xz');p.write_bytes(wire);rows.append(dict(name=name,path=str(p),wire=len(wire),raw=len(raw),wire_sha=h(wire),raw_sha=h(raw),many=n,tiny=sum(x<=256 for x in sizes),min_member=min(sizes),max_member=max(sizes)))
print(json.dumps(rows,indent=2))
