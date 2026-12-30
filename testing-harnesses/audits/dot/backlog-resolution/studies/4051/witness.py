import pathlib,sys,json,contextlib,io,importlib.util
base=pathlib.Path(__file__).resolve().parent.parent
def load(name,path):s=importlib.util.spec_from_file_location(name,path);m=importlib.util.module_from_spec(s);s.loader.exec_module(m);return m
cpp=load('cpp4048',base/'4048/experiment.py');java=load('java4050',base/'4050/experiment.py')
def main(root,jar):
 root=pathlib.Path(root);root.mkdir(exist_ok=True);buf=io.StringIO()
 with contextlib.redirect_stdout(buf):cpp.main(root)
 a=json.loads(buf.getvalue());assert a==json.load(open(base/'4048/out/result.json'))
 buf=io.StringIO()
 with contextlib.redirect_stdout(buf):java.main(root,pathlib.Path(jar))
 b=json.loads(buf.getvalue());assert b==json.load(open(base/'4050/out/result.json'))
 print(json.dumps({'files':a['files']+b['files']},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
