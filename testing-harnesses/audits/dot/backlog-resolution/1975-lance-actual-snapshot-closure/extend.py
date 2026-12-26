import lance,pyarrow as pa,pathlib,hashlib,json
from digest import digest
p=pathlib.Path(__file__).parent
s=(p/'produce.py').read_text();exec(s[s.index('def info('):s.index('rows=[]\nfor case')])
j=json.loads((p/'data/producer-receipts.json').read_text())
for case in ['stable-v2','classic-v1']:
 root=p/'data'/case;ds=lance.dataset(str(root));have={r['version'] for r in j['snapshots'] if r['case']==case}
 for v in ds.versions():
  n=v['version']
  if n not in have:
   j['snapshots'].append(record(lance.dataset(str(root),version=n),case,'compaction-intermediate',root))
j['snapshots'].sort(key=lambda r:(r['case'],r['version']))
(p/'data/producer-receipts.json').write_text(json.dumps(j,indent=2)+'\n')
