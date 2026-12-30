import pathlib,sys,json,contextlib,io,importlib.util,hashlib
base=pathlib.Path(__file__).resolve().parent.parent
def load(name,path):s=importlib.util.spec_from_file_location(name,path);m=importlib.util.module_from_spec(s);s.loader.exec_module(m);return m
flat=load('flat4016',base/'4016/witness.py');mix=load('mix4023',base/'4023/experiment.py')
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def main(root):
 root=pathlib.Path(root);root.mkdir(exist_ok=True);froot=root/'flat';froot.mkdir(exist_ok=True);mroot=root/'mixed';mroot.mkdir(exist_ok=True)
 buf=io.StringIO()
 with contextlib.redirect_stdout(buf):flat.main(froot)
 receipt=json.loads(buf.getvalue());assert receipt==json.load(open(base/'4016/out/witness.json'))
 cases=[]
 for case in receipt['cases']:
  case['merged']='flat/'+case['merged']
  for p in case['sources']:p['path']='flat/'+p['path']
  cases.append(case)
 buf=io.StringIO()
 with contextlib.redirect_stdout(buf):mix.main(mroot)
 receipt=json.loads(buf.getvalue());assert receipt==json.load(open(base/'4023/out/result.json'))
 for c in receipt['cases']:
  out=mroot/f"{c['cohort']}-{c['codec']}-merged.orc";assert sha(out)==c['sha'];src=[]
  for i in range(2):
   p=mroot/f"{c['cohort']}-{c['codec']}-{i}.orc";assert sha(p)==c['sourceSHA'][i];src.append({'path':str(p.relative_to(root)),'sha':sha(p),'bytes':p.stat().st_size})
  cases.append({'codec':c['codec'],'cohort':c['cohort'],'bytes':c['bytes'],'merged':str(out.relative_to(root)),'sha':c['sha'],'sources':src,'stripeBytes':c['unchangedStripeBytes']})
 print(json.dumps({'cases':cases},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1])
