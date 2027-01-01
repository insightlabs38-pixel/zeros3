from pathlib import Path
import json,math,random,subprocess,importlib.util,sys
spec=importlib.util.spec_from_file_location('s',Path('studies/5282/produce.py'));m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
def main():
 root=Path(sys.argv[1]);root.mkdir(exist_ok=False);allrows=json.load(open('studies/5286/out/reference.json'));families={'owner':[Path('/tmp/zs-owner235-5263.go'),Path('owner247/zeros3.go'),Path('owner251/zeros3.go')],'photo':sorted(Path('/tmp/zs-seek-photo5286').glob('photo-*.nii'))};results=[]
 for x in allrows:
  paths=families[x['family']];sources=[p.read_bytes()for p in paths];r=dict(family=x['family'],arms=[])
  for cdc in [a for a in x['arms']if a['mode']=='cdc']:
   matched=math.ceil(len(sources[0])/cdc['versions'][0]['frames']);prior={};rec=dict(cdc_target=cdc['target'],matched_fixed=matched,versions=[])
   for i,(p,raw)in enumerate(zip(paths,sources)):
    cp=root/'cuts.txt';cp.write_text(''.join(f'{min(matched,len(raw)-o)}\n'for o in range(0,len(raw),matched)));wp=root/'frame.zst';subprocess.run(['/tmp/zs-frame5286',str(p),str(cp),str(wp)],check=True);wire=wp.read_bytes();at,rows=m.parse(wire,raw,True);new={};reuse=0;reused_rows=0;rest=[]
    for a in rows:
     b=wire[a['coff']:a['coff']+a['csize']];key=a['sha256']
     if key in prior:m.req(prior[key]==b,'previous exact frame');reuse+=len(b);reused_rows+=1;rest.append(prior[key])
     else:new[key]=b;rest.append(new[key])
    table=wire[at:];m.req(b''.join(rest)+table==wire,'exact entire replay');prior={a['sha256']:wire[a['coff']:a['coff']+a['csize']]for a in rows}
    rng=random.Random(5286);costs=[];q=[]
    for k in range(48):
     n=min(len(raw),(4096,65536,8192)[k%3]);o=rng.randrange(len(raw)-n+1);q.append((o,n));selected=[a for a in rows if a['uoff']<o+n and a['uoff']+a['usize']>o];costs.append(dict(encoded=sum(a['csize']for a in selected),decoded=sum(a['usize']for a in selected),frames=len(selected)))
    qp=root/'queries.txt';qp.write_text(''.join(f'{o} {n}\n'for o,n in q));qo=root/'query.out';subprocess.run(['/tmp/zs-seekable5282','queries',str(wp),str(qp),str(qo)],check=True);m.req(qo.read_bytes()==b''.join(raw[o:o+n]for o,n in q),'official ranges')
    rec['versions'].append(dict(version=i,bytes=len(wire),frames=len(rows),sha256=m.sha(wire),new_distinct_plus_table=sum(map(len,new.values()))+len(table),reused_rows=reused_rows,reused_occurrence_bytes=reuse,query_costs=costs,exact=True))
   r['arms'].append(rec)
  results.append(r)
 print(json.dumps(results,indent=2,sort_keys=True))
if __name__=='__main__':main()
