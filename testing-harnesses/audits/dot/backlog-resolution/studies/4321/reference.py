import pathlib,sys,json,hashlib,importlib.util,array,struct
root=pathlib.Path(__file__).parents[1]
spec=importlib.util.spec_from_file_location('enc',root/'4314/reference.py');enc=importlib.util.module_from_spec(spec);spec.loader.exec_module(enc)
dec=enc.dec
source=pathlib.Path(sys.argv[1]);derived=pathlib.Path(sys.argv[2]);rows=json.loads(pathlib.Path(sys.argv[3]).read_text());out=[]
sha=lambda b:hashlib.sha256(b).hexdigest()
for r in rows:
    if not(r['charlsExact'] and r['ffmpegExact']):continue
    b=(derived/r['file']).read_bytes();original=(source/r['source']).read_bytes();raw=(source/r['rawFile']).read_bytes()
    assert sha(b)==r['wireSHA'] and sha(original)==r['sourceSHA'] and sha(raw)==r['rawSHA']
    shape,preset,wire,start,end=dec.header(b);_,oldPreset,oldWire,oldStart,oldEnd=dec.header(original)
    assert wire==oldWire and start==oldStart and end==oldEnd
    normalized=[v or d for v,d in zip(preset,oldPreset)];assert normalized==list(oldPreset)
    # Make independent semantic default expansion explicit, preserving exact
    # original omitted-field bytes only in the encoded envelope.
    maxval=preset[0] or (1<<shape[2])-1
    scale=(min(maxval,4095)+128)//256
    defaults=[maxval,scale+2,4*scale+3,17*scale+4,64]
    assert defaults==normalized
    loc=b.index(b'\xff\xf8\x00\x0d\x01')+5
    norm=b[:loc]+struct.pack('>5H',*normalized)+b[loc+10:]
    a,shape2,stats=dec.decode(norm);assert bytes(a)==raw and shape2==shape[:3]
    generated,bits,stat=enc.entropy(array.array('H',raw),shape,normalized)
    assert b[:start]+generated+b[end:]==b
    out.append(dict(file=r['file'],sourceSHA=sha(b),rawSHA=sha(raw),shape=shape,encodedPreset=preset,normalizedPreset=normalized,prefixBytes=start,suffixBytes=len(b)-end,stats=stats))
print(json.dumps(out,separators=(',',':')))
