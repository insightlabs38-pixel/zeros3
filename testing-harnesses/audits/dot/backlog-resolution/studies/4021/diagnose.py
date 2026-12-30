import pathlib,sys,json,hashlib,contextlib,io,importlib.util
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('cross4012',base/'4012/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x);m=x.m
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True)
with contextlib.redirect_stdout(io.StringIO()):x.main(root)
witness=json.load(open(base/'4016/out/witness.json'));out=[]
for case in witness['cases']:
 if case['cohort']!='cross-block':continue
 p=root/(case['codec']+'-merged.orc');b=p.read_bytes();assert hashlib.sha256(b).hexdigest()==case['sha'];psstart=len(b)-1-b[-1];raw=b[psstart:-1];f=m.raws(raw);fields=m.m.fields(raw)
 # Native candidate emitted compression block (3) before footer length (1).
 old=b''.join(v for n,v in f if n not in(1,3,5))+b''.join(v for k in (3,1,5)for n,v in f if n==k)
 assert len(old)==len(raw);candidate=b[:psstart]+old+bytes([len(old)])
 sha=hashlib.sha256(candidate).hexdigest()
 if case['codec']=='zlib':assert sha=='25d20b1cd8b4ac77db9421893c715da2e4d542697aedbcfbfdd0605c140baf83'
 assert m.m.fields(old)==fields
 out.append({'codec':case['codec'],'canonicalSHA':case['sha'],'candidateSHA':sha,'bytes':len(b),'canonicalPostscriptFieldOrder':[n for n,_ in f],'candidatePostscriptFieldOrder':[n for n,_ in m.raws(old)],'semanticFieldsEqual':True})
print(json.dumps({'cases':out},sort_keys=True,separators=(',',':')))
