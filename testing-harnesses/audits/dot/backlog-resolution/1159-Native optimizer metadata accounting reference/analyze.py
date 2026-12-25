import json,re,sys
from collections import defaultdict
data=defaultdict(dict);plans=defaultdict(dict)
for line in open(sys.argv[1]):
 m=re.search(r'metadata1159 small=(\d+) phase=([^ ]+) scope=([^ ]+) physical_logical=(\d+) physical_allocated=(\d+) stats=(\{.*\})',line)
 if m:
  n,phase,scope,logical,alloc,j=m.groups();data[int(n),phase][scope]=(int(logical),int(alloc),json.loads(j));continue
 m=re.search(r'metadata1159 small=(\d+) phase=([^ ]+) optimizer=(\{.*\})',line)
 if m:
  n,phase,j=m.groups();plans[int(n)][phase]=json.loads(j)
for (n,phase),sc in data.items():
 if 'whole' not in sc or 'family' not in sc:continue
 l,a,s=sc['whole']; fl,fa,f=sc['family']
 au=s.get('authority') or {}
 print('STATS',n,phase,'roots',s['current_object_count'],s['version_count'],'family',f['current_object_count'],f['version_count'],'chunks',s['chunk_store_file_bytes'],'manifest',s['manifest_file_bytes'],'journal',s['journal_file_bytes'],'authrecords',au.get('record_file_bytes',0),'repmetadata',s.get('representation_metadata_file_bytes',0),'temp',s['temporary_file_bytes'],'named_actual',s['actual_store_file_bytes'],'physical_length',l,'physical_alloc',a)
 if (l,a)!=(fl,fa):print('warning physical walk changed between scopes')
 for k in ['chunk_store_file_bytes','manifest_file_bytes','journal_file_bytes','actual_store_file_bytes','representation_metadata_file_bytes']:
  if s.get(k)!=f.get(k):print('scope-sensitive observed',k,s.get(k),f.get(k))
for n,ps in plans.items():
 for phase,p in ps.items():
  print('PLAN',n,phase,'nodes/options/applied/retired',p['Nodes'],p['Options'],p['Applied'],p['Retired'],[(k,p[k]['bytes'],p[k]['meta_bytes'],p[k]['component_bytes']) for k in ['Current','Planned','CDCOnly']])
