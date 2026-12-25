import re,json,sys
data={}
for l in open(sys.argv[1]):
 m=re.search(r'metadata1164 small=(\d+) apply=(\w+) phase=(\S+) scope=whole physical_logical=(\d+) physical_allocated=(\d+) stats=(\{.*\})',l)
 if m:
  n,a,p,log,alloc,j=m.groups();data[n,a,p]=(int(log),int(alloc),json.loads(j))
 m=re.search(r'metadata1164 small=(\d+) apply=(\w+) phase=repack-result report=(\{.*\})',l)
 if m:
  n,a,j=m.groups();d=json.loads(j);print("repack",n,a,{k:v for k,v in d.items() if isinstance(v,(int,float)) and ('pack' in k or 'bytes' in k or 'record' in k)})
 m=re.search(r'metadata1164 small=(\d+) apply=(\w+) phase=(\S+) optimizer=(\{.*\})',l)
 if m:
  n,a,p,j=m.groups();d=json.loads(j);print("plan",n,a,p,d['Nodes'],d['Options'],d['Applied'],d['Retired'],d['Current']['bytes'],d['Planned']['bytes'])
for (n,a,p),(l,al,d) in data.items():
 print(n,a,p,'file',l,'alloc',al,'named',d['actual_store_file_bytes'],'chunks',d['chunk_store_file_bytes'],'manifest',d['manifest_file_bytes'],'journal',d['journal_file_bytes'],'authority',(d.get('authority') or {}).get('record_file_bytes',0))
for n in ('0','256'):
 x=data[n,'false','after-repack'];y=data[n,'true','after-repack'];print('final delta',n,y[0]-x[0],y[1]-x[1],round(100*(y[0]/x[0]-1),3),round(100*(y[1]/x[1]-1),3))
