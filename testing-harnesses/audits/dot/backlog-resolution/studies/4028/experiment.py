import pathlib,sys,json,hashlib,subprocess,importlib.util
import pyorc,pyarrow as pa,pyarrow.orc as orc
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('merge4026',base/'4026/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x);m=x.m;j=x.j;s=x.x.s

def get_bounds(p):
 b,ft,*_=x.tail(p);f=m.fields(ft[7][2]);g=m.fields(m.one(f,4));return b,f,g

def edge(g,lo):
 exact=1 if lo else 2;bound=4 if lo else 5
 assert not(exact in g and bound in g)
 return (m.one(g,exact),True)if exact in g else (m.one(g,bound),False)if bound in g else None

def select(values,lo):
 assert all(v is not None for v in values);winner=(min if lo else max)(v[0]for v in values)
 return winner,any(b==winner and exact for b,exact in values)

def main(root,jar):
 root=pathlib.Path(root);root.mkdir(exist_ok=True);jar=pathlib.Path(jar);assert hashlib.sha256(jar.read_bytes()).hexdigest()=='3632062a776c261f9c7a523cd9134b1526afdd4c4687ffec5b0ac52f62209c1b'
 t,manifest=s.table();r=t.to_pylist();results=[]
 for case in ('tie','outside','inside'):
  inputs=[];allrows=[]
  for i,rows in enumerate((r[:800],r[800:])):
   transformed=[]
   for k,row in enumerate(rows):
    if i==0:
     # Long writer extrema produce lower A*1023 and upper z*1022+'{'.
     prefix=('A'if k%2==0 else 'z')*1023;txt=prefix+'é'+row['path']
    else:
     lo={'tie':'A'*1023,'outside':'@','inside':'B'}[case];hi={'tie':'z'*1022+'{','outside':'~','inside':'y'}[case];txt=lo if k%2==0 else hi
    transformed.append({'path':row['path'],'text':txt})
   allrows.extend(transformed);p=root/f'{case}-{i}.json';p.write_text(''.join(json.dumps(v,ensure_ascii=False,separators=(',',':'))+'\n'for v in transformed));out=root/f'{case}-{i}.orc';args=['java','-Xmx256m','-jar',str(jar),'convert','-s','struct<path:string,text:string>','-o',str(out),str(p)];q=subprocess.run(args,capture_output=True,timeout=120);assert q.returncode==0,q.stderr[-1000:];inputs.append(out)
  values=[get_bounds(p)for p in inputs];lows=[edge(v[2],True)for v in values];highs=[edge(v[2],False)for v in values];low,lex=select(lows,True);high,hexact=select(highs,False)
  actual=[r['text'].encode()for r in allrows];assert (low==min(actual) if lex else low<min(actual));assert (high==max(actual) if hexact else high>max(actual))
  merged=root/f'{case}-merged.orc';q=subprocess.run(['java','-Xmx256m','-jar',str(jar),'merge','-o',str(merged),*map(str,inputs)],capture_output=True,timeout=120);assert q.returncode==0,q.stderr[-1000:];r0,st,data=get_bounds(merged);jl,jle=edge(data,True);jh,jhe=edge(data,False);logical=orc.ORCFile(merged).read();assert logical.to_pylist()==allrows
  guard=(jl==min(actual) if jle else jl<min(actual)) and (jh==max(actual) if jhe else jh>max(actual))
  # This is an external comparison, not a success assertion about Java. The strict
  # native reference above must remain true. Observe any producer tie outcome.
  if case=="tie":assert lows[0][0]==lows[1][0] and highs[0][0]==highs[1][0] and lex and hexact
  else:assert guard
  assert x.stripe_hash(r0,x.tail(merged)[1])==sum([x.stripe_hash(v[0],x.tail(p)[1])for v,p in zip(values,inputs)],[])
  results.append({'case':case,'rows':len(actual),'sourceSHA':[hashlib.sha256(v[0]).hexdigest()for v in values],'mergedSHA':hashlib.sha256(r0).hexdigest(),'predictedLowerExact':lex,'predictedUpperExact':hexact,'javaLowerExact':jle,'javaUpperExact':jhe,'javaLowerMatches':jl==low,'javaUpperMatches':jh==high,'safeJavaBounds':guard,'referenceStrictSafe':True,'javaLowerStrictSafe':(jl==min(actual) if jle else jl<min(actual)),'javaUpperStrictSafe':(jh==max(actual) if jhe else jh>max(actual)),'lowerTie':lows[0][0]==lows[1][0],'upperTie':highs[0][0]==highs[1][0]})
 print(json.dumps({'manifest':manifest,'cases':results},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
