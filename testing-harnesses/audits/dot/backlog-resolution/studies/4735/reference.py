"""Original DuckDB RLE value/count spans and exact raw value range receipts."""
import pathlib,sys,json,hashlib,struct,random,duckdb
sha=lambda b:hashlib.sha256(b).hexdigest()
widths={'TINYINT':1,'SMALLINT':2,'INTEGER':4,'BIGINT':8,'UINTEGER':4,'HUGEINT':16,'FLOAT':4,'DOUBLE':8}
def raw(v,typ):
 w=widths[typ]
 if typ in ('FLOAT','DOUBLE'):return struct.pack('<f' if w==4 else '<d',v)
 return (v&((1<<(8*w))-1)).to_bytes(w,'little')
def seg(z,a,bs):
 w=widths[a['segment_type']];at=12288+a['block_id']*bs+8+a['block_offset'];p=z[at:12288+(a['block_id']+1)*bs];co=struct.unpack_from('<Q',p)[0];assert co>=8 and co<=len(p) and co%8==0;pos=0;i=0;v=[];runs=[]
 while pos<a['count']:
  assert 8+(i+1)*w<=co and co+(i+1)*2<=len(p);n=struct.unpack_from('<H',p,co+2*i)[0];assert n<=a['count']-pos;b=p[8+i*w:8+(i+1)*w];v.extend([b]*n);pos+=n;runs.append(dict(end=pos,count=n,raw=b.hex()));i+=1
 end=co+2*i;assert len(v)==a['count'];n=len(v);ranges=[];rng=random.Random(4735)
 for off,k in [(0,min(17,n)),(max(0,min(n,65535)-8),min(41,n-max(0,min(n,65535)-8))),(max(0,n-17),min(17,n)),(n,0)]+[(i,min(137,n-i)) for i in rng.sample(range(n),min(5,n))]:
  ranges.append(dict(offset=off,count=k,sha=sha(b''.join(v[off:off+k]))))
 return v,dict(column=a['column_name'],rowGroup=a['row_group_id'],start=a['start'],count=a['count'],block=a['block_id'],offset=a['block_offset'],bytes=end,physicalWidth=w,sourceSHA=sha(p[:end]),decodedSHA=sha(b''.join(v)),countOffset=co,runs=runs,ranges=ranges)
ordinary=pathlib.Path(sys.argv[1]);forced=pathlib.Path(sys.argv[2]);out=[]
for x in json.load(open('studies/4717/out/source.json'))['rows']:
 p=ordinary/x['file'];z=p.read_bytes();assert sha(z)==x['sourceSHA'];c=duckdb.connect(str(p),read_only=True);ref=dict(c.execute('select rowid,group_id from fact').fetchall());c.close();rows=[]
 for a in x['fact']:
  if a['compression']!='RLE':continue
  v,r=seg(z,a,x['blockSize']);checked=0
  for j,b in enumerate(v):
   rid=a['row_group_id']*x['rowGroup']+a['start']+j
   if rid not in ref:continue
   assert b==raw(ref[rid],a['segment_type']);checked+=1
  rows.append(r|dict(visibleChecked=checked))
 out.append(dict(lane='ordinary',profile=x['profile'],file=x['file'],blockSize=x['blockSize'],sourceSHA=x['sourceSHA'],rows=rows))
for label,meta in [('initial','initial-source.json'),('extended','source.json')]:
 x=json.load(open('studies/4734/out/'+meta));p=forced/(label+'.duckdb');z=p.read_bytes();assert sha(z)==x['sourceSHA'];c=duckdb.connect(str(p),read_only=True);rr=c.execute('select * from ctrl order by id').fetchall();c.close();names=['id','s8','s16','u32','s64','f64','f32']+(['h128'] if label=='extended' else []);h=hashlib.sha256()
 for row in rr:
  h.update(struct.pack('<QbhIqdf',*row[:7]))
  if label=='extended':h.update(raw(row[7],'HUGEINT'))
 assert h.hexdigest()==x['logicalSHA'];rows=[]
 for a in x['rows']:
  if a['compression']!='RLE':continue
  v,r=seg(z,a,x['blockSize']);i=names.index(a['column_name']);off=a['row_group_id']*x['rowGroup']+a['start'];assert v==[raw(row[i],a['segment_type']) for row in rr[off:off+a['count']]];rows.append(r|dict(visibleChecked=len(v)))
 out.append(dict(lane='forced',profile=label,file=p.name,blockSize=x['blockSize'],sourceSHA=x['sourceSHA'],rows=rows))
if '--full' not in sys.argv:
 for x in out:
  for a in x['rows']:
   runs=a.pop('runs');h=hashlib.sha256()
   for q in runs:h.update(struct.pack('<QH',q['end'],q['count']));h.update(bytes.fromhex(q['raw']))
   a.update(runCount=len(runs),runsSHA=h.hexdigest(),maxRun=max(q['count'] for q in runs),zeroRuns=sum(q['count']==0 for q in runs))
print(json.dumps(dict(rows=out),separators=(',',':')))
