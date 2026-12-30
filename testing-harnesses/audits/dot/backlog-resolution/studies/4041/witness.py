import importlib.util,pathlib,sys,json,contextlib,io
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('java4025',base/'4025/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x);j=x.j;m=x.m
root=pathlib.Path(sys.argv[1]);jar=pathlib.Path(sys.argv[2]);buf=io.StringIO()
with contextlib.redirect_stdout(buf):x.main(root,jar)
assert json.loads(buf.getvalue())==json.load(open(base/'4025/out/result.json'))
rows=[]
for p in sorted(root.glob('output-*.orc')):
 b=p.read_bytes();psstart=len(b)-1-b[-1];ps=m.fields(b[psstart:-1]);fs=psstart-m.one(ps,1);f=m.fields(j.decode(b[fs:psstart],m.one(ps,2,0),m.one(ps,3,256<<10))[0]);r=j.inspect(p);r['calendar']=m.one(f,11,0);r['separateStripeStatisticsLength']=m.one(ps,7,0);assert r['calendar'] in (1,2) and r['separateStripeStatisticsLength']==0;rows.append(r)
print(json.dumps({'files':rows},sort_keys=True,separators=(',',':')))
