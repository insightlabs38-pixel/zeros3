"""Independent actual four-mode DuckDB bitpacking segment/group and selected range proofs."""
import pathlib,sys,json,struct,hashlib,duckdb,random
sha=lambda b:hashlib.sha256(b).hexdigest()
def decode(p,width,count):
 end=struct.unpack_from('<Q',p)[0];assert end==len(p);ng=(count+2047)//2048;mt=end-4*ng;assert mt>=8;mask=(1<<(8*width))-1;out=[];groups=[]
 desc=[struct.unpack_from('<I',p,end-4*(j+1))[0] for j in range(ng)]
 for j,d in enumerate(desc):
  mode,start=d>>24,d&0xffffff;stop=(desc[j+1]&0xffffff) if j+1<ng else mt;assert 8<=start<stop<=mt;g=p[start:stop];n=min(2048,count-j*2048);get=lambda i:int.from_bytes(g[i*width:(i+1)*width],'little')
  if mode==2:vs=[get(0)]*n;used=width;bw=0
  elif mode==3:vs=[(get(0)+i*get(1))&mask for i in range(n)];used=2*width;bw=0
  else:
   assert mode in (4,5);base=get(0);bw=get(1);assert 0<=bw<=8*width;header=width*(3 if mode==4 else 2);nbytes=((n+31)//32)*4*bw;packed=g[header:header+nbytes];assert len(packed)==nbytes;res=[]
   for at in range(0,n,32):
    v=int.from_bytes(packed[(at//32)*4*bw:(at//32+1)*4*bw],'little');res.extend((v>>(j*bw))&((1<<bw)-1) for j in range(min(32,n-at)))
   vs=[(v+base)&mask for v in res];used=header+nbytes
   if mode==4:
    prev=get(2)
    for i,v in enumerate(vs):prev=(prev+v)&mask;vs[i]=prev
  assert used<=len(g);out+=vs;groups.append(dict(mode=mode,offset=start,limit=stop,bytes=used,width=bw,count=n,sampleSHA=sha(b''.join(v.to_bytes(width,'little') for v in vs))))
 assert len(out)==count;return out,groups
def ranges(vals,width):
 n=len(vals);q=[];rng=random.Random(4722)
 for at,k in [(0,min(17,n)),(max(0,min(n,2048)-8),min(33,n-max(0,min(n,2048)-8))),(max(0,n-17),min(17,n)),(n,0)]+[(i,min(97,n-i)) for i in rng.sample(range(n),min(n,5))]:
  q.append(dict(offset=at,count=k,sha=sha(b''.join(v.to_bytes(width,'little') for v in vals[at:at+k]))))
 return q
out=[];ordinary=pathlib.Path(sys.argv[1]);forced=pathlib.Path(sys.argv[2]);original=json.load(open('studies/4720/out/reference.json'))['rows'];meta=json.load(open('studies/4717/out/source.json'))['rows']
for m,ref in zip(meta,original):
 z=(ordinary/m['file']).read_bytes();assert sha(z)==m['sourceSHA'];rows=[]
 for x in ref['rows']:
  at=12288+x['block']*m['blockSize']+8+x['offset'];p=z[at:at+x['bytes']];assert sha(p)==x['sourceSHA'];v,g=decode(p,x['physicalWidth'],x['count']);assert g==x['groups'];rows.append(x|dict(ranges=ranges(v,x['physicalWidth'])))
 out.append(dict(lane='ordinary',profile=m['profile'],file=m['file'],sourceSHA=m['sourceSHA'],blockSize=m['blockSize'],rows=rows))
for a in json.load(open('studies/4721/out/archive.json')):
 m=json.load(open('studies/4721/out/'+a['source']));p=forced/(a['label']+'.duckdb');z=p.read_bytes();assert sha(z)==a['sourceSHA'];c=duckdb.connect(str(p),read_only=True);rr=c.execute('select * from ctrl order by id').fetchall();c.close();assert sha(json.dumps(rr,separators=(',',':')).encode())==m['logicalSHA'];names=['id','runs','neg_delta','s16','u8','s8','u32','wide'];rows=[]
 for x in m['storage']:
  if x['compression']!='BitPacking':continue
  width={'BIGINT':8,'SMALLINT':2,'UTINYINT':1,'TINYINT':1,'UINTEGER':4}[x['segment_type']];at=12288+x['block_id']*65536+8+x['block_offset'];n=struct.unpack_from('<Q',z,at)[0];part=z[at:at+n];vals,g=decode(part,width,x['count']);idx=names.index(x['column_name']);row=x['row_group_id']*8192+x['start'];expected=[r[idx]&((1<<(8*width))-1) for r in rr[row:row+x['count']]];assert vals==expected
  rows.append(dict(rowGroup=x['row_group_id'],column=x['column_name'],segment=x['segment_id'],count=x['count'],block=x['block_id'],offset=x['block_offset'],bytes=n,physicalWidth=width,sourceSHA=sha(part),decodedSHA=sha(b''.join(v.to_bytes(width,'little') for v in vals)),visibleChecked=len(vals),groups=g,ranges=ranges(vals,width)))
 out.append(dict(lane='forced',profile=a['label'],file=p.name,sourceSHA=a['sourceSHA'],blockSize=65536,rows=rows))
print(json.dumps(dict(rows=out),separators=(',',':')))
