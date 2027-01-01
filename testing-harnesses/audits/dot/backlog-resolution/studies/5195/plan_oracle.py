from pathlib import Path
import json,sys
from fastavro import reader
root=Path(sys.argv[1]);by={(x['case'],x['snapshot']):x for l in Path('studies/5195/out/verify.jsonl').read_text().splitlines() if (x:=json.loads(l))}
def av(p):
 with p.open('rb') as f:return list(reader(f))
for case in sorted(root.iterdir()):
 m=json.loads((case/'metadata'/(case/'metadata/current.txt').read_text().strip()).read_text())
 for s in m['snapshots']:
  data=[];man=[];v=by[(case.name,s['snapshot-id'])];plan={x['file']:x for x in v['plans']}
  for ml in av(case/'metadata'/s['manifest-list'].split('/')[-1]):
   n=ml['manifest_path'].split('/')[-1];stats=[0,0,0];seq=ml['sequence_number'];first=ml.get('first_row_id');assigned=first
   for e in av(case/'metadata'/n):
    f=e['data_file'];status=e['status'];stats[status]+=1
    if status==2:continue
    file=f['file_path'].split('/')[-1];r=plan[file];ds=e['sequence_number'] if e['sequence_number'] is not None else seq;fs=e['file_sequence_number'] if e['file_sequence_number'] is not None else seq;fr=f.get('first_row_id')
    if fr is None and assigned is not None:fr=assigned;assigned+=f['record_count']
    assert (fr,ds,fs)==(r['row_id'],r['data_seq'],r['file_seq']);data.append(dict(file=file,status=status,data_seq=ds,file_seq=fs,spec=ml['partition_spec_id'],partition={},rows=f['record_count'],size=f['file_size_in_bytes'],format=f['file_format'],first=fr))
   man.append(dict(file=n,seq=seq,spec=ml['partition_spec_id'],content=ml['content'],first=first,statuses=stats))
  print(json.dumps(dict(case=case.name,snapshot=s['snapshot-id'],seq=s['sequence-number'],schema=s['schema-id'],data=sorted(data,key=lambda x:x['file']),dvs=[],man=sorted(man,key=lambda x:x['file'])),sort_keys=True,separators=(',',':')))
