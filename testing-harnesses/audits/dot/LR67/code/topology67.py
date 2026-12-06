from pathlib import Path
from collections import Counter,defaultdict
import itertools,json,re,sys
def load(root):return [json.loads(x.read_text()) for x in sorted(Path(root).glob('*/index.json'))]
def family(n):
 if n.startswith('fixture-'):return 'fixture'
 return n.split('-',1)[0].lower() if re.match(r'.*-\d+\.\d+',n) else 'unversioned'
def version(n):
 m=re.search(r'-(\d+)\.(\d+)\.(\d+)\.',n)
 return tuple(map(int,m.groups())) if m else (0,0,0)
data=[i for x in sys.argv[1:] for i in load(x)]
print('kind\tname\tfiles\tcomponents\tcomponent_B\towner50_count\towner80_count\towner50_B\tknown_same_sha_B\tstable_owner_B')
sets=defaultdict(list)
for a in data:
 p=a['Parts'];sets[family(a['Name'])].append(a)
 print('image',a['Name'],1,len(p),sum(x['Len'] for x in p),sum(x['OwnerBP']>=5000 for x in p),sum(x['OwnerBP']>=8000 for x in p),sum(x['Len'] for x in p if x['OwnerBP']>=5000),0,0,sep='\t')
for k,v in sorted(sets.items()):
 if len(v)<2:continue
 src=set();owners=set()
 for j,a in enumerate(sorted(v,key=lambda x:(version(x['Name']),x['Name']))):
  p=a['Parts']
  if j:print('adjacent',a['Name'],j+1,len(p),sum(x['Len'] for x in p),sum(x['OwnerBP']>=5000 for x in p),sum(x['OwnerBP']>=8000 for x in p),sum(x['Len'] for x in p if x['OwnerBP']>=5000),sum(x['Len'] for x in p if x['SHA'] in src),sum(x['Len'] for x in p if x['OwnerBP']>=5000 and x['Owner'] in owners),sep='\t')
  src|={i['SHA'] for i in p};owners|={i['Owner'] for i in p if i['OwnerBP']>=5000}
