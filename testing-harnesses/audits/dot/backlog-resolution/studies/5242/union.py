from pathlib import Path
import sys,json,hashlib,tempfile,os,zlib
import tensorstore as ts
sys.path.insert(0,str(Path('studies/5240').resolve()))
from project import ref,merge,sha
def main():
 root=Path(sys.argv[1]);orig=json.load(open('studies/5240/out/actual.json'));known={(x['mode'],x['generation']):x['logical_identity'] for x in json.load(open('studies/5240/out/projection.json'))};ret=[]
 for row in orig['results']:
  mode=row['kind'];src=root/mode;b={'driver':'file','path':str(src)+'/'}
  base=ts.KvStore.open(b).result();m=ts.ocdbt.dump(base).result();ver={x['generation_number']:(x,set())for x in m['versions']}
  def versions(loc,anc):
   here=anc|{ref(loc,src)};d=ts.ocdbt.dump(base,loc).result()
   for x in d['entries']:
    if d['height']==0:ver[x['generation_number']]=(x,here)
    else:versions(x['location'],here)
  for v in m['version_tree_nodes']:versions(v['location'],set())
  def walk(loc,spans):
   spans.add(ref(loc,src));d=ts.ocdbt.dump(base,loc).result()
   for x in d['entries']:
    if d['height']>0:walk(x['location'],spans)
    elif 'indirect_value'in x:spans.add(ref(x['indirect_value'],src))
  by={}
  for g,(v,anc) in ver.items():
   if g==1:continue
   spans=set(anc);walk(v['root']['location'],spans)
   names=['manifest.ocdbt'] if mode=='single' else ['manifest.ocdbt',max(p.name for p in src.glob('manifest.*') if p.name!='manifest.ocdbt')]
   for p in names:spans.add((p,0,(src/p).stat().st_size))
   by[g]=spans
  for gs in ([2],[2,3],[2,5,7],[3,4,6],[5,6,7],[2,3,4,5,6,7]):
   spans=set().union(*(by[g]for g in gs));paths={p for p,_,_ in spans};rawsum=sum(n for _,_,n in spans);union=sum(z-a for iv in merge(spans).values() for a,z in iv)
   assert rawsum==union,'unexpected overlapping distinct atom'
   content={};rows=[];ordinary=[]
   for p,o,n in sorted(spans):
    with (src/p).open('rb') as f:f.seek(o);data=f.read(n);assert len(data)==n
    digest=sha(data)
    if digest in content:assert content[digest]==data
    else:content[digest]=data
    ordinary.append(data);rows.append(dict(path=p,offset=o,length=n,sha256=digest))
   receipt=dict(mode=mode,complete_for=gs,other_versions='not-covered',files=[dict(path=p,size=(src/p).stat().st_size) for p in sorted(paths)],atoms=rows)
   rb=json.dumps(receipt,sort_keys=True,separators=(',',':')).encode();rc=zlib.compress(rb,6)
   whole=sum((src/p).stat().st_size for p in paths);dedup=sum(len(v) for v in content.values())
   # Each dictionary object is explicitly framed by digest, raw length and encoded length.
   encoded_ordinary=sum(8+len(v) for v in ordinary)+len(rb);encoded_dict=sum(48+len(v) for v in content.values())+len(rb)
   zordinary=sum(16+len(zlib.compress(v,6)) for v in ordinary)+len(rc);zdict=sum(48+len(zlib.compress(v,6)) for v in content.values())+len(rc)
   zall=len(zlib.compress(b''.join(ordinary),6))+len(rc)+8
   exact=[];alloc=0
   with tempfile.TemporaryDirectory(prefix='zs-ocdbt-union-',dir='/tmp') as td:
    dst=Path(td)
    for p in sorted(paths):
     target=dst/p;target.parent.mkdir(parents=True,exist_ok=True);fd=os.open(target,os.O_CREAT|os.O_EXCL|os.O_RDWR,0o600)
     try:
      os.ftruncate(fd,(src/p).stat().st_size)
      for x in rows:
       if x['path']!=p:continue
       data=content[x['sha256']];assert sha(data)==x['sha256'] and len(data)==x['length'];assert os.pwrite(fd,data,x['offset'])==len(data)
       assert sha(os.pread(fd,len(data),x['offset']))==x['sha256']
      os.fsync(fd);alloc+=os.fstat(fd).st_blocks*512
     finally:os.close(fd)
    for g in gs:
     source=ts.KvStore.open({'driver':'ocdbt','base':b,'version':g}).result();target=ts.KvStore.open({'driver':'ocdbt','base':{'driver':'file','path':str(dst)+'/'},'version':g}).result()
     keys=sorted(source.list().result());assert keys==sorted(target.list().result());h=hashlib.sha256()
     for k in keys:
      v=source[k];assert target[k]==v;h.update(len(k).to_bytes(4,'little')+k+len(v).to_bytes(8,'little')+v)
     assert h.hexdigest()==known[(mode,g)];exact.append(dict(generation=g,keys=len(keys),identity=h.hexdigest()))
   ret.append(dict(mode=mode,selected=gs,whole_file_union_bytes=whole,raw_extent_union_bytes=union,unique_atom_bytes=dedup,atoms=len(rows),unique_atoms=len(content),ordinary_framed_bytes=encoded_ordinary,dictionary_framed_bytes=encoded_dict,ordinary_atom_zlib_bytes=zordinary,dictionary_atom_zlib_bytes=zdict,ordinary_concat_zlib_bytes=zall,receipt_bytes=len(rb),compressed_receipt_bytes=len(rc),sparse_allocated_bytes=alloc,exact=exact,receipt_sha256=sha(rb),receipt=receipt))
 print(json.dumps(ret,indent=2,sort_keys=True))
if __name__=='__main__':main()
