from pathlib import Path,PurePosixPath
import json,urllib.parse
from fastavro import reader
root=Path('fixtures/impala5072')
cases=sorted(set(x['case'] for f in (Path('studies/5072/out/reference.jsonl'),Path('studies/5072/out/initial-reference.jsonl')) for line in f.read_text().splitlines() if (x:=json.loads(line)).get('case')))
def rows(p):
 with p.open('rb') as f:return list(reader(f))
for case in cases:
 p=root/case;m=json.loads(max((p/'metadata').glob('v*.metadata.json'),key=lambda x:int(x.name.split('.')[0][1:])).read_text());assert m['format-version']==3
 origin=urllib.parse.urlparse(m['location']);prefix=origin.path.rstrip('/')+'/'
 def loc(uri):
  u=urllib.parse.urlparse(uri);assert u.path.startswith(prefix) and (not origin.scheme or (u.scheme,u.netloc)==(origin.scheme,origin.netloc));q=PurePosixPath(u.path[len(prefix):]);assert q.parts[0] in ('data','metadata') and '\\' not in str(q) and '..' not in q.parts;return p/q
 specs={x['spec-id']:x['fields'] for x in m['partition-specs']}
 for snap in m['snapshots']:
  data=[];dvs=[];man=[]
  for ml in rows(loc(snap['manifest-list'])):
   f=loc(ml['manifest_path']);assert f.stat().st_size==ml['manifest_length'];assigned=ml.get('first_row_id');spec=ml['partition_spec_id'];seq=ml['sequence_number'];statuses=[0,0,0]
   for row in rows(f):
    v=row['data_file'];status=row['status'];assert 0<=status<=2;statuses[status]+=1
    dseq=row['sequence_number'] if row['sequence_number'] is not None else seq;fseq=row['file_sequence_number'] if row['file_sequence_number'] is not None else seq;assert 0<=dseq<=fseq<=snap['sequence-number']
    if status==2:continue
    uri=v['file_path'];assert loc(uri).stat().st_size==v['file_size_in_bytes']
    part={str(x['field-id']):v['partition'][x['name']] for x in specs[spec]};assert all(x is None or isinstance(x,int) for x in part.values())
    common=dict(file=loc(uri).name,status=status,data_seq=dseq,file_seq=fseq,spec=spec,partition=part,rows=v['record_count'],size=v['file_size_in_bytes'],format=v['file_format'])
    if ml['content']==0:
     assert v['content']==0;first=v.get('first_row_id')
     if first is None and assigned is not None:first=assigned;assigned+=v['record_count']
     data.append(dict(**common,first=first))
    else:
     assert v['content']==1 and v['file_format']=='PUFFIN';dvs.append(dict(**common,ref=loc(v['referenced_data_file']).name,offset=v['content_offset'],length=v['content_size_in_bytes']))
   man.append(dict(file=f.name,seq=seq,spec=spec,content=ml['content'],first=ml.get('first_row_id'),statuses=statuses))
  by={x['file']:x for x in data};assert len(by)==len(data);assert len({x['ref'] for x in dvs})==len(dvs)
  for x in dvs:
   y=by[x['ref']];assert x['spec']==y['spec'] and x['partition']==y['partition'] and x['data_seq']>=y['data_seq'] and 0<=x['rows']<=y['rows'] and 4<=x['offset']<=x['size']-x['length']
  print(json.dumps(dict(case=case,snapshot=snap['snapshot-id'],seq=snap['sequence-number'],schema=snap['schema-id'],data=sorted(data,key=lambda x:x['file']),dvs=sorted(dvs,key=lambda x:x['ref']),man=sorted(man,key=lambda x:x['file'])),sort_keys=True,separators=(',',':')))
