"""Actual DuckDB DICT_FSST three representation modes, selected semantic and physical source oracle."""
import pathlib,sys,json,struct,hashlib,duckdb,random,collections
sha=lambda b:hashlib.sha256(b).hexdigest();align=lambda n:(n+7)//8*8
def unpack(b,n,w):
 assert 0<=w<=32 and len(b)==((n+31)//32)*4*w;out=[]
 for at in range(0,n,32):
  z=int.from_bytes(b[(at//32)*4*w:(at//32+1)*4*w],'little');out.extend((z>>(j*w))&((1<<w)-1) for j in range(min(32,n-at)))
 return out
def symbols(b):
 assert len(b)>=17;v=struct.unpack_from('<Q',b)[0];assert v>>32==20190218 and v&255==1;n=(v>>8)&255;zero=b[8];assert zero in (0,1);h=list(b[9:17]);s=[]
 if zero:assert h[0]>0;h[0]-=1;s=[b'\0']
 at=17
 for i in range(1,9):
  width=(i&7)+1
  for _ in range(h[i&7]):assert at+width<=len(b);s.append(b[at:at+width]);at+=width
 assert len(s)==n and at==len(b);return s
def decode(b,s):
 out=bytearray();i=0
 while i<len(b):
  x=b[i];i+=1
  if x==255:assert i<len(b);out.append(b[i]);i+=1
  else:assert x<len(s);out+=s[x]
 return bytes(out)
def digest(v):
 h=hashlib.sha256()
 for x in v:
  if x is None:h.update(b'\0')
  else:h.update(b'\1'+struct.pack('<Q',len(x))+x)
 return h.hexdigest()
def segment(z,a,bs):
 at=12288+a['block_id']*bs+8+a['block_offset'];p=z[at:12288+(a['block_id']+1)*bs];ds,dc,mode,lw,iw,ss=struct.unpack_from('<IIBBBxI',p);assert dc and mode in (0,1,2) and lw<=32 and iw<=32
 dstart=16;dend=dstart+ds;ss0=align(dend);ss1=ss0+ss;l0=align(ss1);l1=l0+((dc+31)//32)*4*lw;i0=align(l1);i1=i0+((a['count']+31)//32)*4*iw;assert i1<=len(p)
 if mode==0:assert ss==0;s=[]
 else:s=symbols(p[ss0:ss1])
 lengths=unpack(p[l0:l1],dc,lw);assert lengths[0]==0 and sum(lengths)==ds;offsets=[0]
 for n in lengths:offsets.append(offsets[-1]+n)
 dictionary=[None]+[(p[dstart+offsets[i]:dstart+offsets[i+1]] if mode==0 else decode(p[dstart+offsets[i]:dstart+offsets[i+1]],s)) for i in range(1,dc)]
 ids=list(range(1,a['count']+1)) if mode==2 else unpack(p[i0:i1],a['count'],iw);assert all(i<dc for i in ids);vals=[dictionary[i] for i in ids];ranges=[];rng=random.Random(4725);n=a['count']
 for off,k in [(0,min(17,n)),(max(0,min(n,32)-5),min(37,n-max(0,min(n,32)-5))),(max(0,n-17),min(17,n)),(n,0)]+[(i,min(71,n-i)) for i in rng.sample(range(n),min(6,n))]:
  entries={ids[j]//32 for j in range(off,off+k) if ids[j]!=0};indexGroups=set(j//32 for j in range(off,off+k)) if mode!=2 and iw else set()
  physical=sum(offsets[min(dc,(g+1)*32)]-offsets[g*32] for g in entries)+len(indexGroups)*4*iw
  ranges.append(dict(offset=off,count=k,sha=digest(vals[off:off+k]),physicalBytes=physical,indexGroups=len(indexGroups),dictionaryGroups=len(entries)))
 return vals,dict(column=a['column_name'],rowGroup=a['row_group_id'],start=a['start'],count=a['count'],block=a['block_id'],offset=a['block_offset'],bytes=i1,sourceSHA=sha(p[:i1]),mode=mode,dictCount=dc,dictBytes=ds,symbolBytes=ss,symbolCount=len(s),lengthWidth=lw,indexWidth=iw,semanticSHA=digest(vals),ranges=ranges)
ordinary=pathlib.Path(sys.argv[1]);forced=pathlib.Path(sys.argv[2]);out=[]
for x in json.load(open('studies/4717/out/source.json'))['rows']:
 path=ordinary/x['file'];z=path.read_bytes();assert sha(z)==x['sourceSHA'];c=duckdb.connect(str(path),read_only=True);fact=dict(c.execute('select rowid,label from fact').fetchall());source=dict(c.execute('select rowid,line from source').fetchall());c.close();rows=[]
 for a in x['fact']+x['source']:
  if a['compression']!='DICT_FSST':continue
  v,r=segment(z,a,x['blockSize']);ref=fact if a['column_name']=='label' else source;visible=0
  for j,b in enumerate(v):
   row=a['row_group_id']*x['rowGroup']+a['start']+j
   if row not in ref:continue
   q=ref[row];assert b==(q.encode() if q is not None else None),(x['profile'],a['column_name'],row,b,q);visible+=1
  rows.append(r|dict(visibleChecked=visible))
 out.append(dict(lane='ordinary',profile=x['profile'],file=x['file'],blockSize=x['blockSize'],sourceSHA=x['sourceSHA'],rows=rows))
x=json.load(open('studies/4724/out/source.json'));path=forced/x['file'];z=path.read_bytes();assert sha(z)==x['sourceSHA'];c=duckdb.connect(str(path),read_only=True);rr=c.execute('select * from strings order by id').fetchall();c.close();assert sha(json.dumps(rr,ensure_ascii=False,separators=(',',':')).encode())==x['logicalSHA'];names=['id','unique_str','low','repeated'];rows=[]
for a in x['rows']:
 if a['compression']!='DICT_FSST':continue
 v,r=segment(z,a,x['blockSize']);i=names.index(a['column_name']);off=a['row_group_id']*x['rowGroup']+a['start'];ref=[x[i].encode() if x[i] is not None else None for x in rr[off:off+a['count']]];assert v==ref;rows.append(r|dict(visibleChecked=len(v)))
out.append(dict(lane='forced',profile='strings',file=x['file'],blockSize=x['blockSize'],sourceSHA=x['sourceSHA'],rows=rows))
print(json.dumps(dict(rows=out),separators=(',',':')))
