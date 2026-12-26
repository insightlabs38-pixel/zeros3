import pathlib,struct,uuid,collections,hashlib,json,shutil,tempfile,lance,pyarrow as pa
from digest import digest
from pyroaring import BitMap
root=pathlib.Path(__file__).parent/'data'
def varint(b,i):
 v=0
 for shift in range(0,70,7):
  if i>=len(b):raise ValueError('short protobuf varint')
  x=b[i];i+=1
  if shift==63 and x>1:raise ValueError('protobuf overflow')
  v|=(x&127)<<shift
  if x<128:return v,i
 raise ValueError('protobuf varint bound')
def wire(b):
 out=collections.defaultdict(list);i=0
 while i<len(b):
  k,i=varint(b,i);f,w=k>>3,k&7
  if f<1:raise ValueError('field zero')
  if w==0:v,i=varint(b,i)
  elif w==2:
   n,i=varint(b,i)
   if n>len(b)-i:raise ValueError('field bound')
   v=b[i:i+n];i+=n
  elif w in (1,5):
   n=8 if w==1 else 4
   if n>len(b)-i:raise ValueError('fixed field')
   v=b[i:i+n];i+=n
  else:raise ValueError('unsupported protobuf wire')
  out[f].append(v)
 return out
def one(m,k,default=None):
 x=m.get(k,[])
 if len(x)>1:raise ValueError('duplicate singular field '+str(k))
 return x[0] if x else default
def text(b):
 if not isinstance(b,bytes):raise ValueError('expected text')
 return b.decode()
def rel(b):
 p=text(b) if isinstance(b,bytes) else b
 if not p or any(x in ('','.','..') for x in p.split('/')) or '://' in p or '\x00' in p:raise ValueError('path')
 return p
def section(b,off,limit):
 if not isinstance(off,int) or off<0 or off>limit-4:raise ValueError('section offset')
 n=struct.unpack_from('<I',b,off)[0]
 if n>limit-off-4:raise ValueError('section length')
 return wire(b[off+4:off+4+n])
def packed_signed(m,k):
 out=[]
 for v in m.get(k,[]):
  if isinstance(v,int):out.append(v)
  else:
   i=0
   while i<len(v):x,i=varint(v,i);out.append(x)
 return [((v&0xffffffff)-(1<<32) if v&0x80000000 else v&0xffffffff) for v in out]
def manifest_path(table,v):
 for name in [f'{v}.manifest',f'{(1<<64)-1-v:020}.manifest']:
  p=table/'_versions'/name
  if p.is_file():return p
 raise ValueError('missing manifest')
def parse(table,v):
 p=manifest_path(table,v);b=p.read_bytes()
 if len(b)<16:raise ValueError('manifest size')
 off,maj,minor,magic=struct.unpack('<QHH4s',b[-16:])
 if magic!=b'LANC' or (maj,minor)!=(0,2):raise ValueError('manifest footer')
 m=section(b,off,len(b)-16)
 if one(m,3)!=v:raise ValueError('manifest version')
 flags=one(m,9,0);writer=one(m,10,0)
 # Conservative flat known feature domain; support local data, inline DV, explicit path, stable lineage.
 allowed=(1<<0)|(1<<1)|(1<<2)|(1<<3)|(1<<5)|(1<<7)|(1<<8)|(1<<11)|(1<<13)|(1<<19)|(1<<21)
 if flags&~allowed or m.get(18) or m.get(22):raise ValueError(f'unsupported manifest flags {flags:#x}, base paths, tree or overlays')
 paths={str(p.relative_to(table))};fragments=[];indices=[];seen=set();deletions=[]
 tx=one(m,12,b'')
 if tx:paths.add('_transactions/'+rel(tx))
 def file_path(q,expected=0):
  f=table/q
  if not f.is_file() or expected and f.stat().st_size!=expected:raise ValueError('file missing/wrong size '+q)
  paths.add(q);return f
 for raw in m.get(2,[]):
  a=wire(raw);fid=one(a,1,0);physical=one(a,4,0)
  if fid in seen or physical<0 or a.get(11):raise ValueError('duplicate fragment or unsupported overlay')
  seen.add(fid);files=[]
  for sub in a.get(2,[]):
   f=wire(sub)
   if f.get(7):raise ValueError('external data base')
   q=rel(one(f,1));n=one(f,6,0);file_path('data/'+q,n)
   ids=packed_signed(f,2);ci=packed_signed(f,3)
   if one(f,4,0)>=2 and len(ids)!=len(ci):raise ValueError('field mapping')
   files.append(dict(path=q,fields=ids,column_indices=ci,size=n))
  dead=0
  if a.get(3):
   x=wire(one(a,3));kind=one(x,1,0);dead=one(x,4,0)
   if x.get(7) or kind not in (0,1) or dead>physical:raise ValueError('deletion descriptor')
   if one(x,8) is not None:
    if one(x,5) is not None:raise ValueError('mixed deletion location')
    offsets=list(BitMap.deserialize(one(x,8)));where='inline'
   else:
    ext='arrow' if kind==0 else 'bin';q=one(x,5)
    q=rel(q) if q is not None else f'_deletions/{fid}-{one(x,2,0)}-{one(x,3,0)}.{ext}'
    if not q.startswith('_deletions/') or not q.endswith('.'+ext):raise ValueError('deletion suffix')
    fn=file_path(q);where=str(fn.relative_to(table))
    if kind==1:offsets=list(BitMap.deserialize(fn.read_bytes()))
    else:
     with pa.ipc.open_file(str(fn)) as f:
      t=f.read_all()
     if t.num_columns!=1 or t.column(0).type!=pa.uint32():raise ValueError('deletion IPC schema')
     offsets=t.column(0).to_pylist()
   if len(offsets)!=dead or len(set(offsets))!=len(offsets) or any(i<0 or i>=physical for i in offsets):raise ValueError('deletion count/bounds')
   deletions.append(dict(fragment=fid,where=where,kind=kind,count=dead))
  fragments.append(dict(id=fid,physical_rows=physical,rows=physical-dead,files=files))
 if one(m,6) is not None:
  isec=section(b,one(m,6),off)
  for raw in isec.get(1,[]):
   x=wire(raw)
   if x.get(9):raise ValueError('external index base')
   uid=uuid.UUID(bytes=one(wire(one(x,1)),1));q='_indices/'+str(uid)
   listed=[]
   for f in x.get(10,[]):
    y=wire(f);path=rel(one(y,1));file_path(q+'/'+path,one(y,2,0));listed.append(path)
   if not listed:
    pp=table/q
    if pp.is_dir():
     for f in pp.rglob('*'):
      if f.is_file():file_path(str(f.relative_to(table)));listed.append(str(f.relative_to(pp)))
   # Some internal indices have inline details, e.g. fragment reuse; no file directory required.
   indices.append(dict(uuid=str(uid),name=text(one(x,3,b'')),dataset_version=one(x,4,0),files=sorted(listed)))
 for p in paths:file_path(p)
 return dict(flags=flags,writer_flags=writer,version=v,fragments=fragments,indices=indices,deletions=deletions,paths=sorted(paths))
def main():
 raw=json.loads((root/'producer-receipts.json').read_text());rows=[]
 for r in raw['snapshots']:
  t=root/r['case'];v=r['version'];a=parse(t,v)
  exp=[{k:x[k] for k in ['id','physical_rows','rows','files']} for x in r['fragments']]
  assert a['fragments']==exp,(r['case'],v,a['fragments'],exp)
  with tempfile.TemporaryDirectory(prefix='zs-lance-closure-') as tmp:
   dst=pathlib.Path(tmp)
   for p in a['paths']:
    f=dst/p;f.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(t/p,f)
   ds=lance.dataset(str(dst),version=v)
   tab=ds.to_table(with_row_id=True)
   assert (len(tab),digest(tab))==(r['rows'],r['digest']),(r['case'],v,len(tab),r['rows'])
   assert sorted(str(x) for x in ds.list_indices())==sorted(r['indices'])
   # Indexed-vs-scan queries are independently checked on copied versions.
   q=ds.to_table(columns=['id','size'],filter='size > 40 AND size < 80',use_scalar_index=True)
   z=ds.to_table(columns=['id','size'],filter='size > 40 AND size < 80',use_scalar_index=False)
   assert q.sort_by('id').equals(z.sort_by('id'))
   if any(i['name']=='vec_index' for i in a['indices']):
    # Query same native index before and after exact copy, rather than expect approximate top-k to be exhaustive.
    args=dict(columns=['id'],nearest={'column':'vec','q':[0.1]*8,'k':10,'nprobes':4})
    q=ds.to_table(**args);orig=lance.dataset(str(t),version=v).to_table(**args);assert q.equals(orig)
  receipt={p:dict(bytes=(t/p).stat().st_size,sha256=hashlib.sha256((t/p).read_bytes()).hexdigest()) for p in a['paths']}
  a.update(case=r['case'],operation=r['operation'],rows=r['rows'],digest=r['digest'],receipt=receipt,bytes=sum(x['bytes'] for x in receipt.values()))
  rows.append(a);print(r['case'],v,r['operation'],len(a['paths']),a['bytes'],len(a['deletions']),len(a['indices']),flush=True)
 history=[]
 for case in sorted(set(x['case'] for x in rows)):
  rs=[r for r in rows if r['case']==case];u={x['sha256']:x['bytes'] for r in rs for x in r['receipt'].values()};history.append(dict(case=case,versions=len(rs),separate=sum(r['bytes'] for r in rs),union=sum(u.values()),objects=len(u)))
 print(history)
 (root.parent/'results.json').write_text(json.dumps(dict(snapshots=rows,history=history),indent=2)+'\n')
if __name__=='__main__':main()
