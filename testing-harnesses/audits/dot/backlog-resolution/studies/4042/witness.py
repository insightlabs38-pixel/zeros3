import pathlib,sys,json,hashlib,importlib.util,contextlib,io
base=pathlib.Path(__file__).resolve().parent.parent
def load(name,path):s=importlib.util.spec_from_file_location(name,path);m=importlib.util.module_from_spec(s);s.loader.exec_module(m);return m
old=load('mixed4024',base/'4024/witness.py');java=load('java4031',base/'4031/experiment.py')
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def main(root,jar,latest=None):
 root=pathlib.Path(root);root.mkdir(exist_ok=True);d=root/'prior';d.mkdir(exist_ok=True);j=root/'java';j.mkdir(exist_ok=True)
 buf=io.StringIO()
 with contextlib.redirect_stdout(buf):old.main(d)
 p=json.loads(buf.getvalue());assert p==json.load(open(base/'4024/out/witness.json'));cases=[]
 for c in p['cases']:
  c['merged']='prior/'+c['merged'];
  for s in c['sources']:s['path']='prior/'+s['path']
  cases.append(c)
 buf=io.StringIO()
 with contextlib.redirect_stdout(buf):java.main(j,pathlib.Path(jar))
 p=json.loads(buf.getvalue());assert p==json.load(open(base/'4031/out/result.json'))
 for i,c in enumerate(p['cases']):
  if i==0:source=[j/'long'/f'output-{k}.orc'for k in range(2)];out=j/'long'/'source-only.orc';label='java-long'
  else:
   name=c['file'].split('-source-only')[0];source=[j/'ties'/f'{name}-{k}.orc'for k in range(2)];out=j/'ties'/c['file'];label='java-'+name
  assert sha(out)==c['sha'];sources=[]
  for k,s in enumerate(source):assert sha(s)==c['sourceSHA'][k];sources.append({'path':str(s.relative_to(root)),'sha':sha(s),'bytes':s.stat().st_size})
  cases.append({'cohort':label,'codec':'zstd','bytes':c['bytes'],'merged':str(out.relative_to(root)),'sha':c['sha'],'sources':sources,'stripeBytes':c['stripeBytes']})
 if latest is not None:
  current=load('current4047',base/'4047/experiment.py');d=root/'current-java';d.mkdir(exist_ok=True);buf=io.StringIO()
  with contextlib.redirect_stdout(buf):current.main(d,pathlib.Path(latest))
  c=json.loads(buf.getvalue());assert c==json.load(open(base/'4047/out/result.json'));out=d/'source-only.orc';assert sha(out)==c['sha'];sources=[]
  for k in range(2):
   p=d/f'output-{k}.orc';assert sha(p)==c['sourceSHA'][k];sources.append({'path':str(p.relative_to(root)),'sha':sha(p),'bytes':p.stat().st_size})
  cases.append({'cohort':'java-current-long','codec':'zstd','bytes':c['bytes'],'merged':str(out.relative_to(root)),'sha':c['sha'],'sources':sources,'stripeBytes':c['stripeBytes']})
 print(json.dumps({'cases':cases},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2],sys.argv[3] if len(sys.argv)>3 else None)
