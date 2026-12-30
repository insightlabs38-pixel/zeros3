import pathlib,sys,json,contextlib,io,importlib.util
base=pathlib.Path(__file__).resolve().parent.parent
def load(name,path):s=importlib.util.spec_from_file_location(name,path);m=importlib.util.module_from_spec(s);s.loader.exec_module(m);return m
java=load('current4045',base/'4045/experiment.py');compose=load('strict4031',base/'4031/experiment.py')
def main(root,jar):
 root=pathlib.Path(root);root.mkdir(exist_ok=True);buf=io.StringIO()
 with contextlib.redirect_stdout(buf):java.main(root,pathlib.Path(jar))
 assert json.loads(buf.getvalue())==json.load(open(base/'4045/out/result.json'))
 receipt=compose.compose([root/'output-0.orc',root/'output-1.orc'],root/'source-only.orc')
 print(json.dumps(receipt,sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
