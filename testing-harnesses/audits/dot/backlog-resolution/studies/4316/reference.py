"""Serialized source-bound carrier economics; no native storage claims."""
import pathlib,sys,json,struct,zlib,array,hashlib,importlib.util,time
root=pathlib.Path(__file__).parents[1]
def module(name,location):
    spec=importlib.util.spec_from_file_location(name,location);m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);return m
enc=module('enc',root/'4314/reference.py');dec=enc.dec
sha=lambda b:hashlib.sha256(b).digest()
def write_group(entries,raw,geometry,mode):
    # Entries are deduplicated by complete original encoded identity.
    w,h,word=geometry;out=bytearray(struct.pack('<4sHHBBI32s',b'JSC1',w,h,word,mode,len(entries),sha(raw)))
    compressed=[(zlib.compress(v,3),v) for v in entries]
    if mode==1:carrier=zlib.compress(raw,3)
    elif mode==2:carrier=min(entries,key=lambda v:(len(v),sha(v)))
    else:carrier=b''
    out+=struct.pack('<I',len(carrier))+carrier
    for encoded in entries:
        out+=sha(encoded)
        if mode==0:
            payload=zlib.compress(encoded,3);out+=struct.pack('<BI',0,len(payload))+payload
        elif mode==2 and encoded==carrier:out+=b'\x01'
        else:
            shape,preset,scan,start,end=dec.header(encoded)
            pref,suf=encoded[:start],encoded[end:]
            out+=struct.pack('<BBHHH5H',2,shape[2],shape[3],len(pref),len(suf),*(preset or (0,)*5))
            out+=pref+suf
    return bytes(out)
def read_group(data):
    pos=0
    def take(n):
        nonlocal pos
        assert pos+n<=len(data);v=data[pos:pos+n];pos+=n;return v
    def get(fmt):return struct.unpack(fmt,take(struct.calcsize(fmt)))
    magic,w,h,word,mode,count,digest=get('<4sHHBBI32s');assert magic==b'JSC1'
    n,=get('<I');carrier=take(n);raw=None
    if mode==1:raw=zlib.decompress(carrier)
    elif mode==2:
        a,shape,stats=dec.decode(carrier);assert shape[:2]==(w,h);raw=bytes(a) if word==2 else bytes(a.tolist())
    else:assert mode==0 and n==0
    if raw is not None:assert len(raw)==w*h*word and sha(raw)==digest
    out={}
    for _ in range(count):
        expected=take(32);typ,=get('<B')
        if typ==0:
            assert mode==0;n,=get('<I');encoded=zlib.decompress(take(n))
        elif typ==1:
            assert mode==2;encoded=carrier
        else:
            assert typ==2 and raw is not None
            precision,component,pn,sn,*preset=get('<BHHH5H');pref=take(pn);suf=take(sn)
            a=array.array('H',raw) if word==2 else raw
            scan,bits,stats=enc.entropy(a,(w,h,precision,component),preset if any(preset) else None)
            encoded=pref+scan+suf
        assert sha(encoded)==expected;assert expected not in out;out[expected]=encoded
    assert pos==len(data);return out
def main():
    base=pathlib.Path(sys.argv[1]);data=json.loads(pathlib.Path(sys.argv[2]).read_text());groups={}
    for r in data['rows']:
        b=(base/r['file']).read_bytes();raw=(base/r['raw']).read_bytes();assert sha(b).hex()==r['wireSHA'] and sha(raw).hex()==r['rawSHA']
        k=(r['rawSHA'],r['width'],r['height'],r['bits']//8)
        if k not in groups:groups[k]=dict(raw=raw,entries={},sources=[])
        g=groups[k];assert g['raw']==raw;g['entries'][sha(b)]=b;g['sources'].append(r['file'])
    rows=[]
    for (rawSHA,w,h,word),g in sorted(groups.items()):
        entries=list(g['entries'].values());row=dict(rawSHA=rawSHA,width=w,height=h,word=word,originals=len(g['sources']),distinct=len(entries),raw=len(g['raw']),wire=sum(map(len,entries)),sourceNames=g['sources'])
        for mode,name in [(0,'ordinary'),(1,'rawCarrier'),(2,'wireCarrier')]:
            payload=write_group(entries,g['raw'],(w,h,word),mode)
            got=read_group(payload);assert got==g['entries']
            row[name]=len(payload);row[name+'SHA']=sha(payload).hex()
        row['chosen']=min(['ordinary','rawCarrier','wireCarrier'],key=lambda name:(row[name],['ordinary','wireCarrier','rawCarrier'].index(name)))
        rows.append(row);print(row['sourceNames'],row['ordinary'],row['rawCarrier'],row['wireCarrier'],row['chosen'],file=sys.stderr,flush=True)
    print(json.dumps(dict(rows=rows,groups=len(rows),distinct=sum(r['distinct'] for r in rows),ordinary=sum(r['ordinary'] for r in rows),rawCarrier=sum(r['rawCarrier'] for r in rows),wireCarrier=sum(r['wireCarrier'] for r in rows),chosen=sum(r[r['chosen']] for r in rows)),separators=(',',':')))
if __name__=='__main__':main()
