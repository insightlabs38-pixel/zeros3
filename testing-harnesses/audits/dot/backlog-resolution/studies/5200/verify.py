from pathlib import Path,PurePosixPath
from fastavro import reader
from pyroaring import BitMap64
import pyarrow.parquet as pq
import json,urllib.parse,struct,zlib,sys
root=Path(sys.argv[1])/'dv_precedence';m=json.loads((root/'metadata'/(root/'metadata/current.txt').read_text().strip()).read_text());assert m['format-version']==3
u0=urllib.parse.urlparse(m['location']);prefix=u0.path.rstrip('/')+'/'
def loc(uri):
 u=urllib.parse.urlparse(uri);assert (u.scheme,u.netloc)==(u0.scheme,u0.netloc) and u.path.startswith(prefix);r=PurePosixPath(u.path[len(prefix):]);assert len(r.parts)==2 and r.parts[0] in ('metadata','data') and '..' not in r.parts;return root/r
def av(p):
 with p.open('rb') as f:return list(reader(f))
java={}
for l in Path('studies/5200/out/java-scan.tsv').read_text().splitlines():
 case,sid,seq,rows=l.split('\t');assert case=='dv_precedence';java[int(sid)]=(int(seq),{n:(None if f=='null' else int(f),int(ds),int(fs),d.split('+') if d else []) for n,f,ds,fs,d in (x.rsplit(':',4) for x in rows.split(','))})
for s in m['snapshots']:
 sid=s['snapshot-id'];seq=s['sequence-number'];data=[];delpos=[];dv=[]
 for ml in av(loc(s['manifest-list'])):
  ms=ml['sequence_number'];first=ml.get('first_row_id');mf=loc(ml['manifest_path']);assert mf.stat().st_size==ml['manifest_length']
  for e in av(mf):
   f=e['data_file'];assert e['status']==1;ds=e['sequence_number'] if e['sequence_number'] is not None else ms;fs=e['file_sequence_number'] if e['file_sequence_number'] is not None else ms;assert 0<=ds<=fs<=seq;p=loc(f['file_path']);assert p.stat().st_size==f['file_size_in_bytes']
   if ml['content']==0:
    assert f['content']==0;t=pq.ParquetFile(p).read();assert t.num_rows==f['record_count']==3;rid=f.get('first_row_id')
    if rid is None and first is not None:rid=first;first+=t.num_rows
    vals=t['i'].to_pylist();assert vals==([1,2,3] if p.name=='a.parquet' else [3,1,2]);data.append(dict(uri=f['file_path'],file=p.name,rid=rid,ds=ds,fs=fs,values=vals))
   else:
    assert f['content']==1
    if f['file_format']=='PARQUET':
     t=pq.ParquetFile(p).read();assert t.num_rows==f['record_count']==2;rows=t.to_pylist();assert len({x['file_path'] for x in rows})==2;delpos.append(dict(file=p.name,ds=ds,rows=rows))
    else:
     assert f['file_format']=='PUFFIN';b=p.read_bytes();assert b[:4]==b[-4:]==b'PFA1';n,flags=struct.unpack('<II',b[-12:-4]);assert flags==0 and b[-16-n:-12-n]==b'PFA1';footer=json.loads(b[-12-n:-12]);a=f['content_offset'];length=f['content_size_in_bytes'];assert a>=4 and a+length<=len(b)-16-n
     matches=[x for x in footer['blobs'] if (x['offset'],x['length'])==(a,length)];assert len(matches)==1;x=matches[0];assert x['type']=='deletion-vector-v1' and x['properties']['referenced-data-file']==f['referenced_data_file'] and int(x['properties']['cardinality'])==f['record_count'];assert not x.get('compression-codec');q=b[a:a+length];assert struct.unpack('>I',q[:4])[0]+8==len(q) and q[4:8]==bytes.fromhex('d1d33964') and zlib.crc32(q[4:-4])==struct.unpack('>I',q[-4:])[0];positions=list(BitMap64.deserialize(q[8:-4]));assert positions==[0,2];dv.append(dict(file=p.name,ref=f['referenced_data_file'],ds=ds,positions=positions,offset=a,length=length,size=len(b)))
 actual={};rows={}
 for d in data:
  candDV=[x for x in dv if d['ds']<=x['ds'] and x['ref']==d['uri']];assert len(candDV)<=1
  if candDV:candidates=[candDV[0]['file']];removed=set(candDV[0]['positions'])
  else:
   cp=[x for x in delpos if d['ds']<=x['ds']];candidates=sorted(x['file'] for x in cp);removed={r['pos'] for x in cp for r in x['rows'] if r['file_path']==d['uri']}
  actual[d['file']]=(d['rid'],d['ds'],d['fs'],candidates);rows[d['file']]=[v for i,v in enumerate(d['values']) if i not in removed]
 assert (seq,actual)==java[sid];assert rows==({'a.parquet':[1,2,3]} if seq==1 else {'a.parquet':[1,2,3],'b.parquet':[3,1,2]} if seq==2 else {'a.parquet':[2,3],'b.parquet':[3,2]} if seq==3 else {'a.parquet':[2],'b.parquet':[3,2]});assert (len(delpos),len(dv))==((0,0) if seq<=2 else (1,0) if seq==3 else (1,1))
 print(json.dumps(dict(snapshot=sid,seq=seq,candidates=actual,survivors=rows,dv=dv,legacy=delpos,java_exact=True),sort_keys=True))
assert len(java)==len(m['snapshots'])==4
