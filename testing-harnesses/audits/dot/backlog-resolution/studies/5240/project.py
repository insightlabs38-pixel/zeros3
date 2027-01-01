from pathlib import Path
import sys,json,hashlib,tempfile,os
import tensorstore as ts
def sha(b):return hashlib.sha256(b).hexdigest()
def ref(s,root):
 kind,rest=s.split('::',1);p,o,n=rest.rsplit(':',2);o,n=int(o),int(n);assert kind in ('btreenode','versionnode','value')
 f=root/p;assert f.is_file() and 0<=o<=o+n<=f.stat().st_size
 return p,o,n
def merge(spans):
 d={}
 for p,o,n in spans:d.setdefault(p,[]).append((o,o+n))
 out={}
 for p,iv in d.items():
  merged=[]
  for a,b in sorted(iv):
   if merged and a<=merged[-1][1]:merged[-1]=(merged[-1][0],max(b,merged[-1][1]))
   else:merged.append((a,b))
  out[p]=merged
 return out
def main():
 root=Path(sys.argv[1]);report=json.load(open('studies/5240/out/actual.json'));ret=[]
 for group in report['results']:
  mode=group['kind'];src=root/mode;b={'driver':'file','path':str(src)+'/'}
  base=ts.KvStore.open(b).result();m=ts.ocdbt.dump(base).result();versions={v['generation_number']:(v,set())for v in m['versions']}
  def ver(loc,prior):
   here=prior|{ref(loc,src)};d=ts.ocdbt.dump(base,loc).result()
   for v in d['entries']:
    if d['height']==0:versions[v['generation_number']]=(v,here)
    else:ver(v['location'],here)
  for v in m['version_tree_nodes']:ver(v['location'],set())
  def walk(loc,spans):
   spans.add(ref(loc,src));d=ts.ocdbt.dump(base,loc).result()
   for x in d['entries']:
    if d['height']>0:walk(x['location'],spans)
    elif 'indirect_value' in x:spans.add(ref(x['indirect_value'],src))
  for row in group['phases']:
   g=row['generation'];v,prior=versions[g];spans=set(prior);walk(v['root']['location'],spans)
   names=['manifest.ocdbt'] if mode=='single' else ['manifest.ocdbt',max(p.name for p in src.glob('manifest.*') if p.name!='manifest.ocdbt')]
   for name in names:spans.add((name,0,(src/name).stat().st_size))
   ranges=merge(spans);manifest=[];written=0;whole=0;allocated=0
   with tempfile.TemporaryDirectory(prefix='zs-ocdbt-sparse-cut-',dir='/tmp') as td:
    dst=Path(td)
    for p,iv in sorted(ranges.items()):
     source=src/p;target=dst/p;target.parent.mkdir(parents=True,exist_ok=True);size=source.stat().st_size;whole+=size
     fd=os.open(target,os.O_CREAT|os.O_EXCL|os.O_RDWR,0o600)
     try:
      os.ftruncate(fd,size);rr=[]
      with source.open('rb') as f:
       for a,z in iv:
        f.seek(a);data=f.read(z-a);assert len(data)==z-a
        assert os.pwrite(fd,data,a)==len(data);assert os.pread(fd,len(data),a)==data;written+=len(data)
        rr.append(dict(offset=a,bytes=len(data),sha256=sha(data)))
      os.fsync(fd);allocated+=os.fstat(fd).st_blocks*512
     finally:os.close(fd)
     manifest.append(dict(path=p,logical_size=size,intervals=rr))
    orig=ts.KvStore.open({'driver':'ocdbt','base':b,'version':g}).result()
    chosen=ts.KvStore.open({'driver':'ocdbt','base':{'driver':'file','path':str(dst)+'/'},'version':g}).result()
    keys=sorted(orig.list().result());assert sorted(chosen.list().result())==keys
    h=hashlib.sha256()
    for k in keys:
     v=orig[k];assert chosen[k]==v;h.update(len(k).to_bytes(4,'little')+k+len(v).to_bytes(8,'little')+v)
    # Explicit version-only identity, omitted bytes not recoverable from this projection.
    receipt=dict(mode=mode,complete_for=g,other_versions='not-covered',files=manifest)
    metabytes=len(json.dumps(receipt,separators=(',',':'),sort_keys=True).encode())
    ret.append(dict(mode=mode,phase=row['phase'],generation=g,keys=len(keys),whole_file_bytes=whole,extent_bytes=written,sparse_allocated_bytes=allocated,interval_receipt_bytes=metabytes,extent_and_receipt_bytes=written+metabytes,full_directory_bytes=group['final_directory_bytes'],logical_identity=h.hexdigest(),receipt=receipt,exact=True))
 print(json.dumps(ret,indent=2,sort_keys=True))
if __name__=='__main__':main()
