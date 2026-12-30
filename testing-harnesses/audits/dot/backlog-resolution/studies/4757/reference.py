"""Original metadata-driven selected projection with exact committed row visibility."""
import json,pathlib,sys,struct,hashlib,duckdb
sha=lambda b:hashlib.sha256(b).hexdigest()
def namespace(n,split):
 p=pathlib.Path(f'studies/{n}/reference.py').read_text();v={};exec(p[:p.index(split)],v);return v
rle=namespace(4735,'\nordinary=');fsst=namespace(4725,'\nordinary=');bit=namespace(4722,'\nout=[];');alp=namespace(4728,'\nordinary=')
root=pathlib.Path(sys.argv[1]);src=json.load(open('studies/4717/out/source.json'))['rows'];meta=json.load(open('studies/4746/out/reference.json'));sizes=json.load(open('studies/4750/out/reference.json'));deletes=json.load(open('studies/4753/out/reference.json'));out=[]
for a,m,sz,d in zip(src,meta,sizes,deletes):
 assert a['profile']==m['profile']==sz['profile']==d['profile'];p=root/a['file'];z=p.read_bytes();assert sha(z)==a['sourceSHA'];t=next(t for t in m['tables'] if t['table']=='fact');v=next(t for t in d['tables'] if t['table']=='fact');size={(x['rowGroup'],x['column'],tuple(x['path']),x['segment']):x['bytes'] for x in sz['rows'] if x['table']=='fact'};allrows=[];allSelected=[];physical=0
 for rid,rg in enumerate(v['groups']):
  n=rg['count'];deleted=set(rg['deleted']);cols=[]
  for col,name,typ in [(0,'id','BIGINT'),(1,'group_id','INTEGER'),(2,'value','DOUBLE'),(3,'label','VARCHAR')]:
   q=next(x['receipt'] for x in t['columns'] if x['rowGroup']==rid and x['column']==col);values=[];start=0
   for j,s in enumerate(q['segments']):
    k=s['count'];b=s['block'];codec=s['codec'];
    if codec==2:
     d=s['stats']['data'];assert d['min']==d['max'] and typ in ('BIGINT','INTEGER');values.extend([d['min']]*k);start+=k;continue
    at=12288+b['block']*a['blockSize']+8+b['offset'];x=dict(column_name=name,row_group_id=rid,start=start,count=k,block_id=b['block'],block_offset=b['offset'],segment_type=typ,compression={3:'RLE',6:'BitPacking',10:'ALP',11:'ALPRD',15:'DICT_FSST'}[codec]);span=size[(rid,col,(),j)];physical+=span
    if codec==6:
     w=8 if typ=='BIGINT' else 4;raw,groups=bit['decode'](z[at:at+span],w,k);values+= [q-(1<<(w*8)) if q>>(w*8-1) else q for q in raw]
    elif codec==3:
     raw,r=rle['seg'](z,x,a['blockSize']);assert r['bytes']==span;values +=[int.from_bytes(b,'little',signed=True) for b in raw]
    elif codec in (10,11):
     raw,r=alp['segment'](z,x,a['blockSize']);assert r['bytes']==span;values +=[struct.unpack('<d',b)[0] for b in raw]
    else:
     raw,r=fsst['segment'](z,x,a['blockSize']);assert r['bytes']==span;values +=[b.decode() if b is not None else None for b in raw]
    start+=k
   assert len(values)==n;valid=[]
   for j,s in enumerate(q['children'][0]['segments']):
    k=s['count'];b=s['block'];codec=s['codec'];stats=s['stats'];
    if codec==2:assert stats['hasNull']!=stats['hasValue'];valid.extend([stats['hasValue']]*k)
    elif codec==14:valid.extend([True]*k) # value codec's own null index is authoritative
    elif codec==1:
     at=12288+b['block']*a['blockSize']+8+b['offset'];span=size[(rid,col,(0,),j)];physical+=span;data=z[at:at+span];valid.extend(bool(data[j//8]>>(j%8)&1) for j in range(k))
    else:raise ValueError(codec)
   assert len(valid)==n;values=[x if valid[j] else None for j,x in enumerate(values)];cols.append(values)
  rows=[(rg['start']+i,*(c[i] for c in cols)) for i in range(n) if rg['start']+i not in deleted];allrows+=rows
  # Selected row intervals crossing actual segment and row-group boundaries are
  # extracted from verified physical rows, not row-number positions after deletes.
  for off in sorted({0,min(17,n),max(0,n-17),max(0,min(n,2048)-8)}):
   k=min(33,n-off);part=[x for x in rows if rg['start']+off<=x[0]<rg['start']+off+k];allSelected.append(dict(start=rg['start']+off,count=k,sha=sha(json.dumps(part,ensure_ascii=False,separators=(',',':')).encode())))
 conn=duckdb.connect(str(p),read_only=True);expected=conn.execute('select rowid,id,group_id,value,label from fact order by rowid').fetchall();conn.close();assert allrows==expected,(a['profile'],len(allrows),len(expected),next((i for i,(x,y) in enumerate(zip(allrows,expected)) if x!=y),None));out.append(dict(profile=a['profile'],visibleRows=len(allrows),projectionSHA=sha(json.dumps(allrows,ensure_ascii=False,separators=(',',':')).encode()),physicalSegmentBytes=physical,selected=allSelected))
print(json.dumps(out,separators=(',',':')))
