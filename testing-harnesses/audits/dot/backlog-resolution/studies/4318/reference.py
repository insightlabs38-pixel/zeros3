import pathlib,sys,json,hashlib,array,importlib.util,subprocess
root=pathlib.Path(__file__).parents[1]
spec=importlib.util.spec_from_file_location('enc',root/'4314/reference.py');enc=importlib.util.module_from_spec(spec);spec.loader.exec_module(enc);dec=enc.dec
base=pathlib.Path(sys.argv[1]);src=json.loads(pathlib.Path(sys.argv[2]).read_text());out=[]
sha=lambda b:hashlib.sha256(b).hexdigest()
for r in src['rows']:
    if 'file' not in r:continue
    b=(base/r['file']).read_bytes();raw=(base/r['raw']).read_bytes()
    assert sha(b)==r['wireSHA'] and sha(raw)==r['rawSHA']
    if r['near']:
        try:dec.decode(b)
        except (AssertionError,ValueError):out.append(dict(name=r['name'],opaqueNear=True,sourceSHA=sha(b)));continue
        raise ValueError('near accepted')
    fmt='gray' if r['word']==1 else 'gray16le'
    proc=subprocess.run(['ffmpeg','-v','error','-f','image2pipe','-c:v','jpegls','-i','pipe:0','-f','rawvideo','-pix_fmt',fmt,'pipe:1'],input=b,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=True)
    words=array.array('H',proc.stdout) if r['word']==2 else proc.stdout
    expected=array.array('H',raw) if r['word']==2 else raw
    shift=r['word']*8-r['bits'];errors=[abs((x>>shift)-y) for x,y in zip(words,expected)]
    assert len(words)==len(expected)
    if max(errors)>0:
        out.append(dict(name=r['name'],sourceSHA=sha(b),rawSHA=sha(raw),ffmpegDifferenceCount=sum(v!=0 for v in errors),ffmpegMaxDifference=max(errors),status='held: valid external producer/decoder disagreed with independent decoder'))
        continue
    a,shape,stats=dec.decode(b);got=bytes(a) if r['word']==2 else bytes(a.tolist());assert got==raw,(r['name'],sha(got),sha(raw))
    header,preset,wire,start,end=dec.header(b)
    a=array.array('H',raw) if r['word']==2 else raw
    gen,bits,counters=enc.entropy(a,header,preset)
    assert b[:start]+gen+b[end:]==b,(r['name'],len(wire),len(gen))
    out.append(dict(name=r['name'],sourceSHA=sha(b),rawSHA=sha(raw),shape=shape,preset=preset,prefixBytes=start,suffixBytes=len(b)-end,stats=stats,entropyBits=bits))
print(json.dumps(out,separators=(',',':')))
