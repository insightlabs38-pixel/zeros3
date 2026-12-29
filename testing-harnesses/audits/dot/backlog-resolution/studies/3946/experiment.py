"""Actual primary-key anchored ordinary Parquet output on verified historical SQLite rows."""
import pathlib,sys,sqlite3,hashlib,struct,json,collections
import pyarrow as pa,pyarrow.parquet as pq
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3912'))
from experiment import parse
base=pathlib.Path(__file__).resolve().parents[1]
pin=json.loads((base/'3932/out/result.json').read_text())
sha=lambda b:hashlib.sha256(b).hexdigest()
def row_bytes(x):
 i,k,n,b=x;key=b"" if k is None else k.encode()
 assert n is not None and b is not None
 return struct.pack('<qIBI',i,n,k is not None,len(key))+key+struct.pack('<I',len(b))+b
def groups(rows,method):
 out=[0];h=0
 for i,row in enumerate(rows,1):
  n=i-out[-1]
  if method=='fixed':cut=n>=2048
  else:
   key=int.from_bytes(hashlib.sha256(struct.pack('<q',row[0]) if method=='key' else row_bytes(row)).digest()[:8],'little')
   if method=='key':h=key
   else:h=((h<<1)+key)&((1<<64)-1)
   cut=n>=3072 or (n>=1024 and h&1023==0)
  if cut:out.append(i);h=0
 if out[-1]!=len(rows):out.append(len(rows))
 return [(a,b,sha(b''.join(bytes.fromhex(sha(row_bytes(r)))for r in rows[a:b])))for a,b in zip(out,out[1:])]
def run(source,output):
 versions={}
 for p in pin['files']:
  f=source/p['file'];assert f.stat().st_size==p['size'] and sha(f.read_bytes())==p['sha']
  with sqlite3.connect('file:'+str(f)+'?mode=ro',uri=True)as db:
   assert db.execute('PRAGMA integrity_check').fetchone()==('ok',)
   rows=db.execute('SELECT id,symbol,n,body FROM items ORDER BY id').fetchall()
  assert len(rows)==len({r[0]for r in rows})
  t=pa.table({'id':pa.array([r[0]for r in rows],type=pa.int64()),'symbol':pa.array([r[1]for r in rows]),'n':pa.array([r[2]for r in rows],type=pa.int32()),'body':pa.array([r[3]for r in rows],type=pa.binary())})
  versions[p['mode']]=(rows,t)
 receipts=[];summary=[]
 for method in ('fixed','value','key'):
  geo={v:groups(rows,method) for v,(rows,t)in versions.items()}
  old={x[2]:x[1]-x[0]for x in geo['base']}
  for dictionary in (False,['symbol']):
   for mode in ('fixed','cdc2'):
    files={}
    for v,(_,t)in versions.items():
     f=output/f'{method}-{bool(dictionary)}-{mode}-{v}.parquet'
     with pq.ParquetWriter(f,t.schema,compression='snappy',use_dictionary=dictionary,data_page_version='2.0',data_page_size=32768,write_batch_size=128,write_page_index=True,use_content_defined_chunking=False if mode=='fixed' else {'min_chunk_size':16384,'max_chunk_size':65536,'norm_level':2})as w:
      for a,z,_ in geo[v]:w.write_table(t.slice(a,z-a),row_group_size=z-a)
     pf=pq.ParquetFile(f);assert pf.read().equals(t); assert [pf.metadata.row_group(i).num_rows for i in range(pf.metadata.num_row_groups)]==[b-a for a,b,_ in geo[v]]
     q=parse(f);files[v]=q;receipts.append(dict(method=method,dictionary=bool(dictionary),mode=mode,version=v,**q))
    unique={p['sha']:p['length']for f in files.values()for p in f['pages']}
    meta=sum(f['bytes']-sum(p['length']for p in f['pages'])for f in files.values())
    basePages={p['sha']for p in files['base']['pages']}
    summary.append(dict(method=method,dictionary=bool(dictionary),mode=mode,unique_wire_metadata=sum(unique.values())+meta,total=sum(f['bytes']for f in files.values()),detail={v:dict(groups=len(geo[v]),group_shared_rows=sum(b-a for a,b,i in geo[v]if i in old),page_shared_bytes=sum(p['length']for p in f['pages']if p['sha']in basePages),rows=len(versions[v][0]))for v,f in files.items()}))
 return dict(summary=summary,files=receipts)
if __name__=='__main__':print(json.dumps(run(pathlib.Path(sys.argv[1]),pathlib.Path(sys.argv[2])),sort_keys=True,separators=(',',':')))
