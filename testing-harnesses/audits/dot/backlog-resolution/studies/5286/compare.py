from pathlib import Path
import sys,json,hashlib,random,math,subprocess,importlib.util
spec=importlib.util.spec_from_file_location('s',Path('studies/5282/produce.py'));m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
def main():
 root=Path(sys.argv[1]);root.mkdir(exist_ok=False);out=Path('studies/5286/out');results=[]
 families={'owner':[Path('/tmp/zs-owner235-5263.go'),Path('owner247/zeros3.go'),Path('owner251/zeros3.go')],'photo':sorted(Path('/tmp/zs-seek-photo5286').glob('photo-*.nii'))}
 for family,paths in families.items():
  sources=[p.read_bytes()for p in paths];rec=dict(family=family,sources=[dict(path=p.name,bytes=len(b),sha256=m.sha(b),git_blob=hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest())for p,b in zip(paths,sources)],arms=[])
  for target in (65536,262144,1048576):
   for mode in ('fixed','cdc'):
    prior={};arm=dict(target=target,mode=mode,versions=[])
    for i,(p,raw)in enumerate(zip(paths,sources)):
     cp=root/'cuts.txt';cp.write_bytes(subprocess.check_output(['/tmp/zs-bounds5286',str(p),str(target),mode]));lengths=[int(x)for x in cp.read_text().split()];m.req(sum(lengths)==len(raw),'cuts exact');wp=root/'frame.zst';subprocess.run(['/tmp/zs-frame5286',str(p),str(cp),str(wp)],check=True);wire=wp.read_bytes();at,rows=m.parse(wire,raw,True);m.req([x['usize']for x in rows]==lengths,'producer boundary')
     new={};restored=[];reuse=0;reuse_rows=0;newocc=0
     for x in rows:
      frame=wire[x['coff']:x['coff']+x['csize']];key=x['sha256']
      if key in prior:m.req(prior[key]==frame,'exact previous frame');restored.append(prior[key]);reuse+=len(frame);reuse_rows+=1
      else:new[key]=frame;newocc+=len(frame);restored.append(new[key])
     table=wire[at:];rebuild=b''.join(restored)+table;m.req(rebuild==wire,'exact target frame and index replay')
     prior={x['sha256']:wire[x['coff']:x['coff']+x['csize']]for x in rows}
     rng=random.Random(5286);q=[]
     for k in range(48):
      n=min(len(raw),(4096,65536,8192)[k%3]);o=rng.randrange(len(raw)-n+1);q.append((o,n))
     costs=[]
     for o,n in q:
      selected=[x for x in rows if x['uoff']<o+n and x['uoff']+x['usize']>o];costs.append(dict(encoded=sum(x['csize']for x in selected),decoded=sum(x['usize']for x in selected),frames=len(selected)))
     qp=root/'query.txt';qp.write_text(''.join(f'{o} {n}\n'for o,n in q));qo=root/'query.out';subprocess.run(['/tmp/zs-seekable5282','queries',str(wp),str(qp),str(qo)],check=True);m.req(qo.read_bytes()==b''.join(raw[o:o+n]for o,n in q),'official selected query')
     arm['versions'].append(dict(version=i,bytes=len(wire),sha256=m.sha(wire),frames=len(rows),table=len(table),reused_rows=reuse_rows,reused_occurrence_bytes=reuse,new_occurrence_bytes=newocc,new_distinct_plus_table=sum(map(len,new.values()))+len(table),query_costs=costs,exact_replay=True,rows=rows))
    rec['arms'].append(arm)
  results.append(rec)
 print(json.dumps(results,indent=2,sort_keys=True))
if __name__=='__main__':main()
