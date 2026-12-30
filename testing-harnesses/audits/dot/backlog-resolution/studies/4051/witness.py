import pathlib,sys,json,contextlib,io,importlib.util
base=pathlib.Path(__file__).resolve().parent.parent
def load(name,path):s=importlib.util.spec_from_file_location(name,path);m=importlib.util.module_from_spec(s);s.loader.exec_module(m);return m
cpp=load('cpp4048',base/'4048/experiment.py');java=load('java4050',base/'4050/experiment.py')
def main(root,jar,matched=False,full=False):
 root=pathlib.Path(root);root.mkdir(exist_ok=True);buf=io.StringIO()
 with contextlib.redirect_stdout(buf):cpp.main(root)
 a=json.loads(buf.getvalue());assert a==json.load(open(base/'4048/out/result.json'))
 buf=io.StringIO()
 with contextlib.redirect_stdout(buf):java.main(root,pathlib.Path(jar))
 b=json.loads(buf.getvalue());assert b==json.load(open(base/'4050/out/result.json'))
 files=a['files']+b['files']
 if matched:
  for n in ((4053,4054,4055) if full else (4053,4054)):
   module=load('matched'+str(n),base/str(n)/'experiment.py');buf=io.StringIO()
   with contextlib.redirect_stdout(buf):module.main(root,pathlib.Path(jar))
   obs=json.loads(buf.getvalue());assert obs==json.load(open(base/str(n)/'out/result.json'));files.extend(c['groupWitness']for c in obs['cases'])
 print(json.dumps({'files':files},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2],len(sys.argv)>3 and sys.argv[3] in ('matched','full'),len(sys.argv)>3 and sys.argv[3]=='full')
