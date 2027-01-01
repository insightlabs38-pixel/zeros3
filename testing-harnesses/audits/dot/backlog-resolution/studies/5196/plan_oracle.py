from pathlib import Path
import json,sys
from fastavro import reader
root=Path(sys.argv[1])/'branch_upgrade';m=json.loads((root/'metadata'/(root/'metadata/current.txt').read_text().strip()).read_text());by={x['snapshot']:x for l in Path('studies/5196/out/verify.jsonl').read_text().splitlines() if (x:=json.loads(l))}
def av(f):
 with f.open('rb') as r:return list(reader(r))
for s in m['snapshots']:
 data=[];man=[];plan={x['uri'].split('/')[-1]:x for x in by[s['snapshot-id']]['rows']}
 for ml in av(root/'metadata'/s['manifest-list'].split('/')[-1]):
  n=ml['manifest_path'].split('/')[-1];seq=ml['sequence_number'];first=ml.get('first_row_id');assigned=first;statuses=[0,0,0]
  for e in av(root/'metadata'/n):
   f=e['data_file'];st=e['status'];statuses[st]+=1;assert st==1;name=f['file_path'].split('/')[-1];r=plan[name];ds=e['sequence_number'] if e['sequence_number'] is not None else seq;fs=e['file_sequence_number'] if e['file_sequence_number'] is not None else seq;fr=f.get('first_row_id')
   if fr is None and assigned is not None:fr=assigned;assigned+=f['record_count']
   assert (fr,ds,fs)==(r['row_id'],r['data_sequence'],r['file_sequence']);data.append(dict(file=name,status=st,data_seq=ds,file_seq=fs,spec=ml['partition_spec_id'],partition={},rows=f['record_count'],size=f['file_size_in_bytes'],format=f['file_format'],first=fr))
  man.append(dict(file=n,seq=seq,spec=ml['partition_spec_id'],content=ml['content'],first=first,statuses=statuses))
 print(json.dumps(dict(case=root.name,snapshot=s['snapshot-id'],seq=s['sequence-number'],schema=s['schema-id'],data=sorted(data,key=lambda x:x['file']),dvs=[],man=sorted(man,key=lambda x:x['file'])),sort_keys=True,separators=(',',':')))
