import pathlib,sys,hashlib,json,io,contextlib,importlib.util
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('case4094',base/'4094/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x);fa=x.x
def main(root,src):
 root=pathlib.Path(root);buf=io.StringIO()
 with contextlib.redirect_stdout(buf):x.main(root,pathlib.Path(src))
 m=json.loads(buf.getvalue());assert m==json.load(open(base/'4094/out/result.json'))
 cores=root/'oldcores';maps=root/'oldmaps';cores.mkdir();maps.mkdir();old=[];oldSources=[];seen=set()
 def rec(p):b=p.read_bytes();return {'path':str(p.relative_to(root)),'bytes':len(b),'sha':fa.sha(b)}
 for q in m['sources']:
  body=(root/q['raw']['path']).read_bytes();h,v,layout=fa.parse(body)[0];key=fa.sha(v)
  p=cores/(key+'.fas')
  if key not in seen:p.write_bytes(fa.stored(v));assert fa.restore(p.read_bytes())==v;old.append(rec(p));seen.add(key)
  r=maps/(pathlib.Path(q['raw']['path']).name+'.json');r.write_text(json.dumps([{'header':h.hex(),'record':key,'layout':layout}],sort_keys=True,separators=(',',':')));mm=rec(r);old.append(mm);oldSources.append({'raw':q['raw'],'map':mm})
 m['oldFiles']=old;m['oldSources']=oldSources
 print(json.dumps(m,sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
