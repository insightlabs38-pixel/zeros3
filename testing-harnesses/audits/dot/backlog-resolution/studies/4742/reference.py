"""Cross-subsystem metadata-only geometry to original native codec semantic read proof."""
import pathlib,sys,json,hashlib,struct,duckdb
sha=lambda b:hashlib.sha256(b).hexdigest()
def namespace(n,split):
 p=pathlib.Path(f'studies/{n}/reference.py').read_text();v={};exec(p[:p.index(split)],v);return v
rle=namespace(4735,'\nordinary=');fsst=namespace(4725,'\nordinary=');bit=namespace(4722,'\nout=[];')
root=pathlib.Path(sys.argv[1]);cat=json.load(open('studies/4738/out/reference.json'))['rows'];geo=json.load(open('studies/4740/out/reference.json'));out=[]
for a,g in zip(cat,geo):
 z=(root/a['profile']).read_bytes();assert sha(z)==a['sourceSHA'];table=next(x for x in a['entries'] if x['kind']==1);c=duckdb.connect(str(root/a['profile']),read_only=True);rows=c.execute('select * from '+table['name']+' order by id').fetchall();c.close();cols=[]
 for i,(col,geometry) in enumerate(zip(table['columns'],g['columns'])):
  values=[];segments=[];name=col['name'];tid=col['type']['id'];typ={11:'TINYINT',12:'SMALLINT',14:'BIGINT',22:'FLOAT',23:'DOUBLE',25:'VARCHAR',30:'UINTEGER',50:'HUGEINT'}[tid];start=0
  for s in geometry['receipt']['segments']:
   p=s['block'];n=s['count'];codec=s['codec'];at=12288+p['block']*65536+8+p['offset'];b=z[at:at+s['byteSize']];assert len(b)==s['byteSize'];x=dict(column_name=name,row_group_id=0,start=start,count=n,block_id=p['block'],block_offset=p['offset'],segment_type=typ)
   if codec==3:
    v,r=rle['seg'](z,x,65536);consumed=r['bytes'];want=[rle['raw'](row[i],typ) for row in rows[start:start+n]];assert v==want
   elif codec==15:
    v,r=fsst['segment'](z,x,65536);consumed=r['bytes'];want=[row[i].encode() if row[i] is not None else None for row in rows[start:start+n]];assert v==want
   elif codec==6:
    v,grp=bit['decode'](b,8,n);consumed=len(b);assert v==[row[i] for row in rows[start:start+n]];v=[struct.pack('<Q',k) for k in v]
   else:raise ValueError(codec)
   assert 0<consumed<=len(b);segments.append(dict(start=start,count=n,codec=codec,declaredBytes=len(b),consumedBytes=consumed,sourceSHA=sha(b),semanticSHA=fsst['digest'](v)));values+=v;start+=n
  assert start==len(rows);n=len(values);ranges=[]
  offsets={0,n,min(31,n),max(0,n-17)}|{max(0,s['start']-8) for s in segments[1:]}
  for off in sorted(offsets):
   size=min(19,n-off);v=values[off:off+size];expected=[(r[i].encode() if r[i] is not None else None) if tid==25 else rle['raw'](r[i],typ) for r in rows[off:off+size]];assert v==expected;ranges.append(dict(offset=off,count=size,semanticSHA=fsst['digest'](v)))
  cols.append(dict(name=name,count=n,semanticSHA=fsst['digest'](values),segments=segments,ranges=ranges))
 out.append(dict(profile=a['profile'],sourceSHA=a['sourceSHA'],columns=cols))
print(json.dumps(out,separators=(',',':')))
