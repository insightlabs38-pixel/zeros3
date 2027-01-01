from pathlib import Path
import sys,json,hashlib,importlib.metadata as meta
import tensorstore as ts
def sha(b):return hashlib.sha256(b).hexdigest()
def filemap(root):
 return {str(p.relative_to(root)):p.read_bytes() for p in sorted(root.rglob('*')) if p.is_file() and not p.name.endswith('.lock')}
def verify_view(spec,want):
 db=ts.KvStore.open(spec).result();keys=db.list().result();assert set(keys)==set(want)
 for k,b in want.items():assert db[k]==b,k
 return len(keys)
def extent(loc,raw):
 kind,path,off,n=loc.split(':')[-4:];off,n=int(off),int(n)
 assert path in raw and 0<=off<=off+n<=len(raw[path]),loc
 return kind,path,off,n
def versions(base,m,raw):
 found={v['generation_number']:v for v in m['versions']};nodes=set()
 def walk(loc):
  nodes.add(extent(loc,raw));d=ts.ocdbt.dump(base,loc).result()
  for x in d['entries']:
   if d['height']==0:found[x['generation_number']]=x
   else:walk(x['location'])
 for v in m['version_tree_nodes']:walk(v['location'])
 return found,nodes
def closure(base,root,raw):
 spans=set();n=0;value_bytes=0
 def walk(loc):
  nonlocal n,value_bytes
  ex=extent(loc,raw);assert ex not in spans;spans.add(ex);d=ts.ocdbt.dump(base,loc).result()
  for x in d['entries']:
   if d['height']>0:walk(x['location'])
   else:
    n+=1
    if 'indirect_value' in x:
     loc=x['indirect_value'];ex=extent(loc,raw);spans.add(ex)
     _,f,o,l=ex;b=ts.ocdbt.dump(base,loc).result();assert b==raw[f][o:o+l];value_bytes+=len(b)
    else:value_bytes+=len(x['inline_value'])
 if 'location'in root:walk(root['location'])
 assert n==root['statistics']['num_keys']
 return spans,n,value_bytes
def measure(spans,raw):
 files={x[1] for x in spans};by={}
 for _,p,a,n in spans:by.setdefault(p,[]).append((a,a+n))
 total=0
 for iv in by.values():
  end=-1
  for a,b in sorted(iv):
   total+=max(0,b-max(a,end));end=max(end,b)
 return dict(spans=len(spans),files=len(files),selected_extent_bytes=total,whole_referenced_file_bytes=sum(len(raw[p]) for p in files))
def cut(root,v):
 d=root/f'v{v}';m=root/f'v{v}.manifest.json'
 return {b'cut/manifest':m.read_bytes(),**{('cut/'+p.name).encode():p.read_bytes() for p in sorted(d.iterdir())}}
def run(root,cutroot,kind):
 root.mkdir();b={'driver':'file','path':str(root)+'/'}
 spec={'driver':'ocdbt','base':b,'target_data_file_size':2147483648,'config':{'manifest_kind':kind,'max_inline_value_bytes':128,'max_decoded_node_bytes':4096,'version_tree_arity_log2':2}}
 base=ts.KvStore.open(b).result();store=ts.KvStore.open(spec).result()
 cat=json.load(open('studies/5204/out/source.json'));old={('catalog/'+x['path']).encode():f"{x['old_size']}:{x['old_sha']}".encode() for x in cat['files']}
 new={('catalog/'+x['path']).encode():f"{x['new_size']}:{x['new_sha']}".encode() for x in cat['files']}
 want={};snapshots={};result=[];initial_filemap={}
 phases=[('base',cut(cutroot,0)|old),('step1',cut(cutroot,1)|new),('step2',cut(cutroot,2)|new),('revert',cut(cutroot,0)|old),('remove',cut(cutroot,0)|{k:v for i,(k,v) in enumerate(old.items()) if i%16}),('reinsert',cut(cutroot,0)|old)]
 for label,target in phases:
  txn=ts.Transaction(atomic=True);x=store.with_transaction(txn)
  for k in sorted(set(want)-set(target)):x.write(k,None).result()
  for k,v in sorted(target.items()):
   if want.get(k)!=v:x.write(k,v).result()
  assert verify_view(spec,want)==len(want)
  assert set(x.list().result())==set(target)
  txn.commit_async().result();assert verify_view(spec,target)==len(target)
  dump=ts.ocdbt.dump(base).result();g=dump['versions'][-1]['generation_number'];assert g not in snapshots
  snapshots[g]=dict(target);raw=filemap(root)
  changed=sorted(p for p,v in raw.items() if initial_filemap.get(p)!=v)
  row=dict(phase=label,generation=g,logical_bytes=sum(map(len,target.values())),keys=len(target),physical_bytes=sum(map(len,raw.values())),physical_files=len(raw),fresh_or_changed_files=len(changed),fresh_or_changed_bytes=sum(len(raw[p]) for p in changed),deleted_files=len(set(initial_filemap)-set(raw)))
  initial_filemap=raw;want=dict(target);result.append(row)
  for oldg,expected in snapshots.items():verify_view({**spec,'version':oldg},expected)
  if label=='step1':
   tx=ts.Transaction(atomic=True);y=store.with_transaction(tx);y.write(b'cut/manifest',b'not a committed manifest').result()
   assert y[b'cut/manifest']!=store[b'cut/manifest'];tx.abort();assert verify_view(spec,want)==len(want)
   assert ts.ocdbt.dump(base).result()['versions'][-1]['generation_number']==g
 raw=filemap(root);dump=ts.ocdbt.dump(base).result();allv,vsp=versions(base,dump,raw);assert set(snapshots)<=set(allv)
 sums=set(vsp)
 for row in result:
  g=row['generation'];v=allv[g];s,n,b=closure(base,v['root'],raw);assert n==len(snapshots[g]) and b==sum(map(len,snapshots[g].values()))
  sums|=s;row['final_directory_selected_root']=measure(s,raw)
 return dict(kind=kind,phases=result,all_versions=sorted(allv),version_tree_nodes=len(vsp),all_selected_historical_roots=measure(sums,raw),final_directory_bytes=sum(map(len,raw.values())),manifest_files=[dict(path=k,bytes=len(v),sha256=sha(v)) for k,v in raw.items() if k.startswith('manifest')],files=[dict(path=k,bytes=len(v),sha256=sha(v)) for k,v in raw.items()],scope='actual local TensorStore atomic transactions, official dump extent binding; no distributed coordinator or native implementation')
def main():
 root=Path(sys.argv[1]);root.mkdir(exist_ok=False);cutroot=Path(sys.argv[2]);r=[run(root/k,cutroot,k) for k in ('single','numbered')]
 print(json.dumps(dict(tensorstore=meta.version('tensorstore'),ml_dtypes=meta.version('ml_dtypes'),results=r),indent=2,sort_keys=True))
if __name__=='__main__':main()
