import pathlib,sys,json,hashlib,importlib.util
base=pathlib.Path(__file__).resolve().parent.parent
s=importlib.util.spec_from_file_location('compose4008',base/'4008/experiment.py');m=importlib.util.module_from_spec(s);s.loader.exec_module(m)
root=pathlib.Path(sys.argv[1]);r=json.load(open(base/'4009/out/result.json'));out=[]
for x in r['files']:
 codec=x['codec'];ranges=[];source=[]
 for i in range(2):
  f=f'{codec}-{i}.orc';raw=(root/f).read_bytes();assert m.m.sha(raw)==x['sourceSHA'][i];source.append({'file':f,'bytes':len(raw),'sha':m.m.sha(raw)})
  for rawsi in m.tail(raw)['fields'][3]:
   s=m.m.fields(rawsi);off=m.m.one(s,1);n=sum(m.m.one(s,k,0) for k in(2,3,4))
   ranges.append({'source':i,'off':off,'length':n,'sha':m.m.sha(raw[off:off+n])})
 f=f'{codec}-merged.orc';raw=(root/f).read_bytes();assert m.m.sha(raw)==x['mergedSHA']
 body=3+sum(v['length']for v in ranges);assert body==m.tail(raw)['bodyEnd']
 out.append({'codec':codec,'sources':source,'ranges':ranges,'merged':f,'mergedSHA':x['mergedSHA'],'mergedBytes':len(raw),'bodyEnd':body,'tailSHA':m.m.sha(raw[body:])})
print(json.dumps({'plans':out},sort_keys=True,separators=(',',':')))
