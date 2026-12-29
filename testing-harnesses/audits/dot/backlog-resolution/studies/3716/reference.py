import hashlib,itertools,json,os,pathlib,subprocess,sys,sysconfig
root=pathlib.Path(sysconfig.get_path('stdlib')).resolve();here=pathlib.Path(__file__).parent
names=['json','csv','gzip','zip','tar','xml','sqlite','decimal','regex','asyncio','url','unittest','email','html','tokenize','ast','difflib','stats']
rows=[]
for task in names:
 r=subprocess.check_output([sys.executable,'-B','-I',str(here/'task.py'),str(root),task],text=True)
 rows.append(json.loads(r))
files={};digest_sizes={};manifest=[]
for p in sorted(root.rglob('*')):
 rel=p.relative_to(root)
 if 'site-packages' in rel.parts or not p.is_file() or p.is_symlink():continue
 with p.open('rb') as f:h=hashlib.file_digest(f,'sha256').hexdigest()
 n=p.stat().st_size;files[str(rel)]=(h,n);digest_sizes[h]=n;manifest.append((str(rel),h,n))
deps={}
for row in rows:
 names2=set(row['opened'])|set(row['loaded'])
 assert names2<=files.keys(),names2-files.keys()
 deps[row['task']]=set(files[p][0]for p in names2)
 row['opened_bytes']=sum(files[p][1]for p in row['opened'])
 row['combined_paths']=len(names2);row['combined_unique_data_bytes']=sum(digest_sizes[h]for h in deps[row['task']])
 row['paths']=[dict(path=p,sha=files[p][0],size=files[p][1])for p in sorted(names2)]
train=names[:12];test=names[12:]
def sz(selected):return sum(digest_sizes[h]for h in selected)
def cover(selected,subset):return [t for t in subset if deps[t]<=selected]
freq={h:sum(h in deps[t]for t in train)for h in set.union(*(deps[t]for t in train))}
total=sum(digest_sizes.values())
results=[]
for frac in (.005,.01,.02,.05,.1,.2):
 budget=int(total*frac);out=[]
 sel=set()
 for h in sorted(freq,key=lambda h:(-freq[h]/max(1,digest_sizes[h]),h)):
  if sz(sel)+digest_sizes[h]<=budget:sel.add(h)
 out.append(('file-frequency-density',sel))
 sel=set()
 while True:
  before=cover(sel,train);options=[]
  for t in train:
   nxt=sel|deps[t];cost=sz(nxt)-sz(sel)
   if nxt!=sel and sz(nxt)<=budget:
    gain=len(cover(nxt,train))-len(before);options.append((gain/max(1,cost),gain,-cost,t,nxt))
  if not options:break
  sel=max(options,key=lambda x:x[:4])[-1]
 out.append(('whole-task-closure-greedy',sel))
 best=(0,0,set())
 for mask in range(1<<len(train)):
  nxt=set.union(set(),*(deps[t]for j,t in enumerate(train)if mask>>j&1));cost=sz(nxt)
  if cost<=budget:
   rank=(len(cover(nxt,train)),-cost)
   if rank>best[:2]:best=(rank[0],rank[1],nxt)
 out.append(('exact-train-task-subset-oracle',best[2]))
 results.append(dict(fraction=frac,budget=budget,metrics=[dict(mode=mode,selected_bytes=sz(selected),selected_digests=len(selected),train_complete=cover(selected,train),holdout_complete=cover(selected,test),holdout_missing={t:sz(deps[t]-selected)for t in test})for mode,selected in out]))
print(json.dumps(dict(python_version=sys.version,stdlib_root_kind="installed standard library excluding site-packages",image_files=len(files),image_logical_bytes=sum(n for _,n in files.values()),image_unique_bytes=total,manifest_sha=hashlib.sha256(json.dumps(manifest,separators=(',',':')).encode()).hexdigest(),train=train,holdout=test,tasks=rows,results=results),indent=2))
