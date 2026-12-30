import pathlib,sys,json,hashlib,contextlib,io,importlib.util
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('compact4058',base/'4058/experiment.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);j=m.j

def main(root,jar):
 root=pathlib.Path(root);buf=io.StringIO()
 with contextlib.redirect_stdout(buf):m.x.main(root,pathlib.Path(jar),True,True)
 receipt=json.loads(buf.getvalue());assert receipt==json.load(open(base/'4051/out/witness-full.json'));result=[]
 for f in receipt['files']:
  path=root/f['file'];raw=path.read_bytes();assert j.m.sha(raw)==f['sha'];info=j.inspect(path);cols={}
  for st in info['stripes']:
   for kind,c,off,n,*_ in st['streams']:
    if kind!=1 or c==0 or n==0:continue
    p=off;end=off+n
    while p<end:
     h=int.from_bytes(raw[p:p+3],'little');ln=h>>1;z=p+3+ln;assert z<=end
     if not h&1:cols.setdefault(c,[]).append((p,z))
     p=z
  selected=[];total=0
  for c,blocks in sorted(cols.items()):
   total+=len(blocks);indices=sorted({0,len(blocks)//2,len(blocks)-1});
   for i in indices:
    p,z=blocks[i];plain,_,_=m.cpp.decode(raw[p:z],4,info['compressionBlock']);recipe=m.seq_recipe(raw[p+3:z],plain);assert m.replay_recipe(recipe,plain)==raw[p+3:z];selected.append({'column':c,'offset':p+3,'bytes':z-p-3,'decoded':len(plain),'sha':j.m.sha(plain),'rawSHA':j.m.sha(raw[p+3:z]),'compactBytes':len(recipe)})
  result.append({'file':path.name,'sha':f['sha'],'block':info['compressionBlock'],'allCompressedDataBlocks':total,'selected':selected})
 print(json.dumps({'files':result,'note':'deterministic first/middle/last compressed block per actual source column; no all-block extrapolation'},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
