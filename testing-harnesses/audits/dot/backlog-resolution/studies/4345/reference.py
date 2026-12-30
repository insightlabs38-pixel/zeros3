"""Serialized exact miniSEED 2/3 source-carrier comparison."""
import pathlib,sys,json,struct,hashlib,zlib,base64,collections,importlib.util
root=pathlib.Path(__file__).parents[1]
def mod(name,path):
 s=importlib.util.spec_from_file_location(name,path);m=importlib.util.module_from_spec(s);s.loader.exec_module(m);return m
recipe=mod('recipe',root/'4333/reference.py');st=recipe.steim
sha=lambda b:hashlib.sha256(b).hexdigest()
b64=lambda b:base64.b64encode(b).decode('ascii')
unb=lambda s:base64.b64decode(s,validate=True)
def layout(record,v):
    data=record['dataOffset'] if v==2 else record['payloadOffset']-record['offset']
    return dict(offset=record['offset'],size=record['size'],data=data,encoding=record['encoding'],order=record['payloadOrder'] if v==2 else (1 if record['encoding'] in (10,11) else 0),n=record['samples'],sid=record['sid'],version=v)
def decode(record,r):
    b=record[r['data']:] if r['data'] else b'';e,n,o=r['encoding'],r['n'],r['order']
    if not n or e not in (1,3,4,5,10,11):return None,None
    if e in (10,11):
        if o!=1:return None,None
        a,_=st.decode(b,n,e);return '<i4',struct.pack('<'+'i'*n,*a)
    fmt={1:'h',3:'i',4:'f',5:'d'}[e];width=struct.calcsize(fmt);a=struct.unpack(('>' if o==1 else '<')+str(n)+fmt,b[:n*width])
    target='i' if e in (1,3) else fmt
    return '<'+target.replace('i','i4').replace('f','f4').replace('d','f8'),struct.pack('<'+str(n)+target,*a)
def group_key(r,dtype):return r['sid']+'|'+dtype
def raw_streams(src,layouts):
    streams=collections.defaultdict(bytearray);pieces=[]
    for r in layouts:
        data=src[r['offset']:r['offset']+r['size']];dtype,raw=decode(data,r);key=None;start=0
        if raw is not None:
            key=group_key(r,dtype);start=len(streams[key]);streams[key].extend(raw)
        pieces.append((data,r,key,start,raw))
    return {k:bytes(v) for k,v in streams.items()},pieces
def describe_pair(a,b):
    x,px=raw_streams(a['src'],a['layouts']);y,py=raw_streams(b['src'],b['layouts'])
    equal={k:v for k,v in x.items() if k in y and v==y[k]}
    return equal,(px,py)
def describe_file(f,pieces,common):
    records=[]
    for data,r,key,start,raw in pieces:
        entry=dict(sha=sha(data),layout=r)
        if key not in common:entry['whole']=b64(data)
        else:
            entry.update(key=key,start=start,rawBytes=len(raw),rawSHA=sha(raw),prefix=b64(data[:r['data']]))
            e,n,o=r['encoding'],r['n'],r['order'];body=data[r['data']:]
            if e in (10,11):
                values=struct.unpack('<'+'i'*n,raw);plan,_,_=recipe.make_recipe(body,list(values),e);entry['plan']=b64(plan)
            else:
                fmt={1:'h',3:'i',4:'f',5:'d'}[e];entry['tail']=b64(body[n*struct.calcsize(fmt):])
        records.append(entry)
    return dict(name=f['name'],sha=sha(f['src']),records=records)
def restore_file(entry,streams):
    out=bytearray()
    for v in entry['records']:
        if 'whole' in v:record=unb(v['whole'])
        else:
            r=v['layout'];raw=streams[v['key']][v['start']:v['start']+v['rawBytes']];assert sha(raw)==v['rawSHA']
            if 'plan' in v:body=recipe.rebuild(unb(v['plan']),list(struct.unpack('<'+'i'*r['n'],raw)))
            else:
                fmt={1:'h',3:'i',4:'f',5:'d'}[r['encoding']];target='i' if r['encoding'] in (1,3) else fmt
                values=struct.unpack('<'+str(r['n'])+target,raw)
                body=struct.pack(('>' if r['order']==1 else '<')+str(r['n'])+fmt,*values)+unb(v['tail'])
            record=unb(v['prefix'])+body
        assert sha(record)==v['sha'] and len(record)==v['layout']['size'];out+=record
    assert sha(out)==entry['sha'];return bytes(out)
def pack(obj):return zlib.compress(json.dumps(obj,separators=(',',':'),sort_keys=True).encode(),3)
def restore(wire):
    x=json.loads(zlib.decompress(wire));out={}
    if x['mode']=='ordinary':
        for r in x['files']:
            p=unb(r['body']);assert sha(p)==r['sha'];out[r['name']]=p
    elif x['mode']=='raw':
        streams={k:unb(v) for k,v in x['streams'].items()}
        for r in x['files']:out[r['name']]=restore_file(r,streams)
    else:
        c=x['carrier'];p=unb(c['body']);assert sha(p)==c['sha'];out[c['name']]=p
        streams,_=raw_streams(p,c['layouts'])
        other=x['other'];out[other['name']]=restore_file(other,streams)
    return out
def main():
 v2=pathlib.Path(sys.argv[1]);v3=pathlib.Path(sys.argv[2])/'libmseed';f2=json.loads(pathlib.Path(sys.argv[3]).read_text());f3=json.loads(pathlib.Path(sys.argv[4]).read_text())
 p2={r['file']:r for r in f2['rows']};p3={pathlib.Path(r['file']).name:r for r in f3['rows'] if r['file'].startswith('libmseed/')}
 rows=[]
 for a in sorted(v2.glob('*.mseed2')):
    b=v3/(a.stem+'.mseed3')
    if not b.is_file():continue
    x=dict(name=a.name,src=a.read_bytes(),layouts=[layout(r,2) for r in p2[a.name]['records']])
    y=dict(name=b.name,src=b.read_bytes(),layouts=[layout(r,3) for r in p3[b.name]['records']])
    expect={x['name']:x['src'],y['name']:y['src']};common,(px,py)=describe_pair(x,y);descX,descY=describe_file(x,px,common),describe_file(y,py,common)
    ordinary=pack(dict(mode='ordinary',files=[dict(name=f['name'],sha=sha(f['src']),body=b64(f['src'])) for f in (x,y)]))
    shared=pack(dict(mode='raw',streams={k:b64(v) for k,v in common.items()},files=[descX,descY]))
    carriers=[]
    for keep,other in [(x,descY),(y,descX)]:
        carriers.append(pack(dict(mode='encoded',carrier=dict(name=keep['name'],sha=sha(keep['src']),body=b64(keep['src']),layouts=keep['layouts']),other=other)))
    both={'ordinary':ordinary,'rawCarrier':shared,'v2Carrier':carriers[0],'v3Carrier':carriers[1]}
    for k,z in both.items():assert restore(z)==expect,(a.stem,k)
    nums={k:len(v) for k,v in both.items()};best=min(nums,key=lambda k:(nums[k],list(nums).index(k)))
    rows.append(dict(pair=a.stem,commonStreams=len(common),commonRawBytes=sum(map(len,common.values())),originalBytes=len(x['src'])+len(y['src']),**nums,chosen=best,serializedSHA={k:sha(v) for k,v in both.items()}))
 print(json.dumps(dict(rows=rows,pairs=len(rows),commonStreams=sum(r['commonStreams'] for r in rows),ordinary=sum(r['ordinary'] for r in rows),rawCarrier=sum(r['rawCarrier'] for r in rows),v2Carrier=sum(r['v2Carrier'] for r in rows),v3Carrier=sum(r['v3Carrier'] for r in rows),chosen=sum(r[r['chosen']] for r in rows)),separators=(',',':')))
if __name__=='__main__':main()
