import pathlib,sys,json,struct,hashlib,importlib.util
import pymseed
root=pathlib.Path(__file__).parents[1]
spec=importlib.util.spec_from_file_location('legacy',root/'4340/reference.py');legacy=importlib.util.module_from_spec(spec);spec.loader.exec_module(legacy)
sha=lambda b:hashlib.sha256(b).hexdigest()
base=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);source=json.loads(pathlib.Path(sys.argv[3]).read_text());rows=[]
for f in source['rows']:
 for r in f['records']:
    enc=r['encoding']
    if enc not in (14,16,30,32):continue
    original=(base/f['file']).read_bytes();assert sha(original)==f['sourceSHA']
    frame=bytearray(original[r['offset']:r['offset']+r['size']]);order='>' if r['payloadOrder']==1 else '<';headerOrder=r['headerOrder']
    n=r['samples'];values=[];gains=range(16) if enc==14 else range(4) if enc==16 else range(11) if enc==30 else range(1)
    mantissas=[0,1,2047,2048,4094,4095] if enc in (14,30) else [0,1,8190,8191,16382,16383] if enc==16 else [0,1,32767,32768,65534,65535]
    for g in gains:
        for m in mantissas:values.append((g<<(14 if enc==16 else 12))|m if enc!=32 else m)
    words=[values[i%len(values)] for i in range(n)];wire=struct.pack(order+str(n)+'H',*words)
    at=r['dataOffset'];frame[at:at+len(wire)]=wire
    expected,gain=legacy.decode(wire,enc,r['payloadOrder'],n)
    name=f'legacy-{enc}-gain-controls.mseed2';p=out/name;p.write_bytes(frame)
    with pymseed.MS3RecordReader(p,unpack_data=True) as reader:
        e=reader.read();assert e.encoding==enc and e.samplecnt==n and e.np_datasamples.astype('<f4' if enc==14 else '<i4').tobytes()==expected
    rows.append(dict(file=name,source=f['file'],sourceSHA=sha(original),derivedSHA=sha(frame),payloadSHA=sha(frame[at:]),rawSHA=sha(expected),rawBytes=len(expected),samples=n,encoding=enc,order=r['payloadOrder'],dataOffset=at,gain=dict(gain)))
print(json.dumps(rows,separators=(',',':')))
