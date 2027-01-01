from pathlib import Path
import sys,json,hashlib
import tensorstore as ts
def ref(s,root):
 kind,rest=s.split('::',1);f,o,n=rest.rsplit(':',2);o,n=int(o),int(n);assert kind in ('btreenode','versionnode','value') and 0<=o<=o+n<=(root/f).stat().st_size
 return kind,f,o,n
def main():
 for label,p in [('uncompressed',Path(sys.argv[1])),('compressed',Path(sys.argv[2]))]:
  for mode in ('single','numbered'):
   root=p/mode;base=ts.KvStore.open({'driver':'file','path':str(root)+'/' }).result();m=ts.ocdbt.dump(base).result();versions={v['generation_number']:(v,set())for v in m['versions']}
   def ver(loc,anc):
    spans=anc|{ref(loc,root)};d=ts.ocdbt.dump(base,loc).result()
    for x in d['entries']:
     if d['height']==0:versions[x['generation_number']]=(x,spans)
     else:ver(x['location'],spans)
   for v in m['version_tree_nodes']:ver(v['location'],set())
   def walk(loc,spans):
    spans.add(ref(loc,root));d=ts.ocdbt.dump(base,loc).result()
    for x in d['entries']:
     if d['height']>0:walk(x['location'],spans)
     elif 'indirect_value'in x:spans.add(ref(x['indirect_value'],root))
   for g,(v,anc) in sorted(versions.items()):
    spans=set(anc)
    if 'location'in v['root']:walk(v['root']['location'],spans)
    names=['manifest.ocdbt'] if mode=='single' else ['manifest.ocdbt',max(q.name for q in root.glob('manifest.*')if q.name!='manifest.ocdbt')]
    for name in names:spans.add(('manifest',name,0,(root/name).stat().st_size))
    out=[]
    for kind,name,o,n in sorted(spans,key=lambda x:(x[1],x[2],x[3],x[0])):
     physical=root/name
     with physical.open('rb')as f:f.seek(o);b=f.read(n)
     assert len(b)==n;out.append(dict(kind=kind,path=name,offset=o,length=n,file_size=physical.stat().st_size,sha256=hashlib.sha256(b).hexdigest()))
    print(json.dumps(dict(label=label,mode=mode,generation=g,extents=out),sort_keys=True,separators=(',',':')))
if __name__=='__main__':main()
