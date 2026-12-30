import pathlib,struct,json,hashlib
root=pathlib.Path('studies/4684/fixtures');rows=json.load(open('studies/4684/out/acquire.txt'));sha=lambda b:hashlib.sha256(b).hexdigest();u16=lambda b,p:struct.unpack_from('<H',b,p)[0];u32=lambda b,p:struct.unpack_from('<I',b,p)[0]
def hdr(b):
 assert len(b)>=32;return dict(start=u32(b,0),end=u32(b,4),unused=u32(b,8),level=b[12],flags=b[13],offsetStart=u32(b,16),count=u32(b,20),offsetEnd=u32(b,24),sha=sha(b[:32]))
def rec(b):
 size=u32(b,0);ko,kn,flags,vo,vn=struct.unpack_from('<HHHHH',b,4);assert size>=14 and size<=len(b) and ko+kn<=size and vo+vn<=size
 return dict(size=size,keyOffset=ko,keyBytes=kn,flags=flags,valueOffset=vo,valueBytes=vn,overlap=max(0,min(ko+kn,vo+vn)-max(ko,vo)),sha=sha(b[:size]),keySHA=sha(b[ko:ko+kn]),valueSHA=sha(b[vo:vo+vn]))
out=[]
for x in rows:
 b=(root/x['file']).read_bytes();assert sha(b)==x['sha']
 if 'node_header' in x['file']:out.append(dict(file=x['file'],header=hdr(b)));continue
 if 'node_record' in x['file']:out.append(dict(file=x['file'],record=rec(b)));continue
 version=3 if 'v3_control' in x['file'] else 1;n=u32(b,0);h=hdr(b[n:]);assert h['start']>=32 and h['end']>=h['start'] and n+h['offsetStart']+4*h['count']<=len(b);records=[];spans=[]
 for i in range(h['count']):
  raw=u32(b,n+h['offsetStart']+4*i);off=raw&0xffff if version==3 else raw;assert h['start']<=off<h['end'];r=rec(b[n+off:n+h['end']]);assert off+r['size']<=h['end'];spans.append((off,off+r['size']));records.append(dict(rawOffset=raw,offset=off,record=r))
 assert all(a[1]<=c[0] for a,c in zip(sorted(spans),sorted(spans)[1:]));out.append(dict(file=x['file'],version=version,sha=sha(b),headerOffset=n,headerDataSHA=sha(b[4:n]),header=h,records=records))
print(json.dumps(dict(rows=out),separators=(',',':')))
