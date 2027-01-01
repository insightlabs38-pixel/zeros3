"""Independent selected-root whole-file closure restore: owned local copies only."""
from pathlib import Path
import sys,tempfile,json,shutil,hashlib
import tensorstore as ts
def sha(b):return hashlib.sha256(b).hexdigest()
def parse(s,root):
 kind,rest=s.split('::',1);p,off,n=rest.rsplit(':',2);off,n=int(off),int(n);assert kind in ('value','btreenode','versionnode')
 f=root/p;assert f.is_file() and 0<=off<=off+n<=f.stat().st_size
 return kind,p,off,n
def main():
 source=Path(sys.argv[1]);report=json.load(open('studies/5235/out/actual.json'));receipts=[]
 for r in report['results']:
  mode=r['kind'];root=source/mode;b={'driver':'file','path':str(root)+'/'}
  base=ts.KvStore.open(b).result();m=ts.ocdbt.dump(base).result()
  versions={x['generation_number']:(x,set()) for x in m['versions']}
  def versionwalk(loc,anc):
   kind,p,o,n=parse(loc,root);assert kind=='versionnode';d=ts.ocdbt.dump(base,loc).result()
   for v in d['entries']:
    if d['height']==0:versions[v['generation_number']]=(v,anc|{p})
    else:versionwalk(v['location'],anc|{p})
  for v in m['version_tree_nodes']:versionwalk(v['location'],set())
  def scan(loc,paths):
   kind,p,o,n=parse(loc,root);assert kind=='btreenode';paths.add(p);d=ts.ocdbt.dump(base,loc).result()
   for v in d['entries']:
    if d['height']>0:scan(v['location'],paths)
    elif 'indirect_value' in v:
     kind,p,o,n=parse(v['indirect_value'],root);assert kind=='value';paths.add(p)
  for row in r['phases']:
   gen=row['generation'];v,parents=versions[gen];need=set(parents);scan(v['root']['location'],need)
   manifests=['manifest.ocdbt'] if mode=='single' else ['manifest.ocdbt',max(p.name for p in root.glob('manifest.*') if p.name!='manifest.ocdbt')]
   need.update(manifests);original=ts.KvStore.open({'driver':'ocdbt','base':b,'version':gen}).result()
   with tempfile.TemporaryDirectory(prefix='zs-ocdbt-selected-',dir='/tmp') as td:
    dest=Path(td)
    for p in need:
     q=dest/p;q.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(root/p,q);assert sha(q.read_bytes())==sha((root/p).read_bytes())
    db=ts.KvStore.open({'driver':'ocdbt','base':{'driver':'file','path':str(dest)+'/'},'version':gen}).result()
    expected=sorted(original.list().result());observed=db.list().result();assert sorted(observed)==expected,(mode,gen,len(expected),len(observed),set(expected)-set(observed),set(observed)-set(expected))
    h=hashlib.sha256()
    for k in expected:
     x=original[k];assert db[k]==x;h.update(len(k).to_bytes(4,'little')+k+len(x).to_bytes(8,'little')+x)
    receipts.append(dict(mode=mode,generation=gen,phase=row['phase'],keys=len(expected),selected_files=len(need),selected_file_bytes=sum((root/p).stat().st_size for p in need),full_final_directory_bytes=r['final_directory_bytes'],logical_identity=h.hexdigest(),files=[dict(path=p,bytes=(root/p).stat().st_size,sha256=sha((root/p).read_bytes())) for p in sorted(need)],exact=True))
 print(json.dumps(receipts,indent=2,sort_keys=True))
if __name__=='__main__':main()
