from pathlib import Path
import base64, hashlib, json, math, time
import pyarrow.parquet as pq
base=Path('/tmp/zs-resume/studies')
out=base/'2131'
def canonical(v):
    if isinstance(v,list): return v
    if v.startswith('base64:'): return base64.b64decode(v[7:])
    return v.encode()
def decode(root):
    meta=json.loads((root/'.zmetadata').read_text())
    record_size=meta['record_size']
    if not isinstance(record_size,int) or record_size<=0: raise ValueError('record size')
    refs={k:json.dumps(v,ensure_ascii=True,separators=(',',':')) for k,v in meta['metadata'].items()}
    count=0
    for k,v in meta['metadata'].items():
        if not k.endswith('/.zarray'): continue
        field=k[:-len('/.zarray')]
        shape=v['shape']; chunks=v['chunks']
        grid=[(s+c-1)//c for s,c in zip(shape,chunks)]
        assert len(shape)==len(chunks) and all(c>0 for c in chunks) and all(s>=0 for s in shape)
        assert v.get('dimension_separator','.')=='.'
        n=math.prod(grid)
        seen=set()
        for p in sorted((root/field).glob('refs.*.parq')):
            i=int(p.name.split('.')[1]); assert 0<=i<(n+record_size-1)//record_size and i not in seen
            seen.add(i); table=pq.read_table(p)
            assert table.num_rows==record_size
            for j,(path,off,size,raw) in enumerate(zip(*(table[c].to_pylist() for c in ('path','offset','size','raw')))):
                ordinal=i*record_size+j
                if ordinal>=n:
                    assert path is None and raw is None
                    continue
                if path is None and raw is None: continue
                if raw is not None:
                    val='base64:'+base64.b64encode(raw).decode()
                else:
                    assert off>=0 and size>=0
                    val=[path] if off==size==0 else [path,off,size]
                coord=[]; q=ordinal
                for axis in reversed(grid):
                    q,r=divmod(q,axis); coord.append(r)
                assert q==0
                key=field+'/'+('.'.join(map(str,reversed(coord))) if coord else '0')
                assert key not in refs
                refs[key]=val; count+=1
    return refs,count
results=[]
for name,source,root in [
    ('fine-256','2129/refs.json','2129/parquet-256'),('fine-4096','2129/refs.json','2129/parquet-4096'),
    ('fine-100000','2129/refs.json','2129/parquet-100000'),('mixed','2130/mixed-catalog.json','2130/mixed-parquet')]:
    before=time.monotonic(); refs,count=decode(base/root)
    expected=json.loads((base/source).read_text())['refs']
    assert set(refs)==set(expected),(name,len(refs),len(expected),sorted(set(refs)^set(expected))[:10])
    changed_meta=0
    for key,value in expected.items():
        got=refs[key]
        if key.rsplit('/',1)[-1].startswith('.z'):
            assert json.loads(canonical(value))==json.loads(canonical(got)),key
            changed_meta+=canonical(value)!=canonical(got)
        else: assert canonical(value)==canonical(got),(name,key,str(value)[:100],str(got)[:100])
    # Existing atomic catalog ingest can bind this explicit local address to an immutable local source.
    # Preserve exact original metadata bytes using the original baseline only to measure physical difference;
    # the generated catalog retains the producer's semantic metadata, not a fabricated original serialization.
    local='s3://scientific/source.h5'
    addresses=sorted({v[0] for v in refs.values() if isinstance(v,list)})
    assert len(addresses)==1
    rebound={k:([local]+v[1:] if isinstance(v,list) else v) for k,v in refs.items()}
    data=json.dumps({'version':1,'refs':rebound},sort_keys=True,separators=(',',':')).encode()
    (out/(name+'.json')).write_bytes(data)
    result=dict(name=name,record_rows=count,total_keys=len(refs),metadata_serialization_changes=changed_meta,original_local_address=addresses[0],catalog_sha256=hashlib.sha256(data).hexdigest(),catalog_bytes=len(data),wall=time.monotonic()-before)
    print(json.dumps(result),flush=True); results.append(result)
(out/'results.json').write_text(json.dumps(results,indent=2))
