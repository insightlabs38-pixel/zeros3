"""Original explicit DuckDB physical bitpacking segments, scalar and list child."""
import pathlib,sys,json,struct,hashlib,duckdb
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();profiles=json.load(open('studies/4717/out/source.json'))['rows'];proof=json.load(open('studies/4718/out/reference.json'))['rows'];out=[]
for x,pr in zip(profiles,proof):
 z=(root/x['file']).read_bytes();assert sha(z)==x['sourceSHA']==pr['sourceSHA'];bs=x['blockSize'];c=duckdb.connect(str(root/x['file']),read_only=True);ext={r[0]:r[1:] for r in c.execute("select rowid,id,amount,detail,dims from fact").fetchall()};c.close();rows=[]
 for a in x['fact']:
  if a['compression']!='BitPacking' or a['column_path']=='[5]':continue
  typ=a['segment_type'];width={'BIGINT':8,'DECIMAL(12,2)':8,'INTEGER':4,'BOOLEAN':1}[typ];mask=(1<<(8*width))-1;block=a['block_id'];b=z[12288+block*bs:12288+(block+1)*bs];assert sha(b)==pr['blocks'][block]['sha'];p=b[8+a['block_offset']:];end=struct.unpack_from('<Q',p)[0];p=p[:end];ng=(a['count']+2047)//2048;mt=end-4*ng;assert 8<=mt<=len(p);groups=[];vals=[]
  desc=[struct.unpack_from('<I',p,end-4*(j+1))[0] for j in range(ng)]
  for j,d in enumerate(desc):
   mode=d>>24;start=d&0xffffff;stop=(desc[j+1]&0xffffff) if j+1<ng else mt;assert 8<=start<stop<=mt;g=p[start:stop];n=min(2048,a['count']-j*2048);nbytes=0
   def get(i):return int.from_bytes(g[i*width:(i+1)*width],'little')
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
   assert used<=len(g);vals+=vs;groups.append(dict(mode=mode,offset=start,limit=stop,bytes=used,width=bw,count=n,sampleSHA=sha(b''.join(v.to_bytes(width,'little') for v in vs))))
  assert len(vals)==a['count'];visible=0
  for j,v in enumerate(vals):
   child=a['column_path']=='[5, 1]';row=a['row_group_id']*x['rowGroup']+(a['start']+j)//(2 if child else 1);r=ext.get(row)
   if r is None:continue
   col=a['column_path']
   expected=r[0] if col=='[0]' else int(r[1]*100) if col=='[4]' else int(r[2]['a']) if col=='[6, 1]' else int(r[2]['b']) if col=='[6, 2]' else r[3][(a['start']+j)%2]
   assert v==(expected&mask),(x['profile'],col,row,v,expected);visible+=1
  rows.append(dict(rowGroup=a['row_group_id'],column=a['column_path'],segment=a['segment_id'],start=a['start'],count=a['count'],block=block,offset=a['block_offset'],bytes=end,physicalWidth=width,sourceSHA=sha(p),decodedSHA=sha(b''.join(v.to_bytes(width,'little') for v in vals)),visibleChecked=visible,groups=groups))
 out.append(dict(profile=x['profile'],sourceSHA=x['sourceSHA'],rows=rows))
print(json.dumps(dict(rows=out),separators=(',',':')))
