from pathlib import Path
import sys,json,random,subprocess,importlib.util
spec=importlib.util.spec_from_file_location('s',Path('studies/5282/produce.py'));m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
out=Path(sys.argv[1]);sources=Path(sys.argv[2]);plans={x['label']:x for x in json.load(open('studies/5289/out/plan.json'))};rows=json.load(open(out/'native.json'));result=[]
for x in rows:
 p=out/(x['Label']+'-'+x['Mode']+'.zst');b=p.read_bytes();plan=plans[x['Label']];m.req(m.sha(b)==plan['target_sha'],'native published exact archive')
 family,old,new=x['Label'].split('-');raw=(sources/f'{family}-{new}.raw').read_bytes();m.req(m.sha(raw)==plan['plain_sha'],'raw source')
 at,frames=m.parse(b,raw,True);rng=random.Random(5289);q=[]
 for i in range(48):
  n=min(len(raw),(4096,65536,17,8192)[i%4]);o=rng.randrange(len(raw)-n+1);q.append((o,n))
 qp=out/'query.txt';qp.write_text(''.join(f'{o} {n}\n'for o,n in q));qo=out/'query.out';subprocess.run(['/tmp/zs-seekable5282','queries',str(p),str(qp),str(qo)],check=True);m.req(qo.read_bytes()==b''.join(raw[o:o+n]for o,n in q),'official seek from native composed output');x['official_queries']=len(q);x['query_concat_sha']=m.sha(qo.read_bytes());result.append(x)
print(json.dumps(result,indent=2,sort_keys=True))
