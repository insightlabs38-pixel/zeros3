from pathlib import Path
import json,hashlib,subprocess,sys,importlib.util
spec=importlib.util.spec_from_file_location('s',Path('studies/5282/produce.py'));m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
def main():
 root=Path(sys.argv[1]);root.mkdir(exist_ok=False);rows=json.load(open('studies/5286/out/reference.json'));families={'owner':[Path('/tmp/zs-owner235-5263.go'),Path('owner247/zeros3.go'),Path('owner251/zeros3.go')],'photo':sorted(Path('/tmp/zs-seek-photo5286').glob('photo-*.nii'))};result=[]
 if len(sys.argv)>2:
  source=Path(sys.argv[2]);families={family:[source/f'{family}-r{i}.raw'for i in range(3)]for family in ('owner','photo')}
 for rec in rows:
  family=rec['family'];paths=families[family];arm=next(a for a in rec['arms']if a['mode']=='cdc'and a['target']==65536);versions=[]
  for i,p in enumerate(paths):
   if family=='owner'and i==0:versions.append(None);continue
   raw=p.read_bytes();cp=root/'cuts.txt';cp.write_bytes(subprocess.check_output(['/tmp/zs-bounds5286',str(p),'65536','cdc']));dest=root/f'{family}-r{i}.zst';subprocess.run(['/tmp/zs-frame5286',str(p),str(cp),str(dest)],check=True);wire=dest.read_bytes();m.req(m.sha(wire)==arm['versions'][i]['sha256'],'exact original producer replay');at,frames=m.parse(wire,raw,True);versions.append((wire,at,frames,dest.name))
  for i in (1,2):
   if versions[i-1]is None:continue
   old,oa,oldframes,oldname=versions[i-1];target,ta,newframes,newname=versions[i];by={x['sha256']:x for x in oldframes};pieces=[]
   for x in newframes:
    src=by.get(x['sha256']);off=x['coff'];n=x['csize'];b=target[off:off+n]
    if src:m.req(old[src['coff']:src['coff']+src['csize']]==b,'frame byte identity');pieces.append(dict(kind='source',offset=src['coff'],length=n,target_offset=off))
    else:pieces.append(dict(kind='literal',offset=off,length=n,target_offset=off))
   pieces.append(dict(kind='literal',offset=ta,length=len(target)-ta,target_offset=ta));merged=[]
   for p in pieces:
    if merged and merged[-1]['kind']==p['kind']and merged[-1]['offset']+merged[-1]['length']==p['offset']and merged[-1]['target_offset']+merged[-1]['length']==p['target_offset']:merged[-1]['length']+=p['length']
    else:merged.append(dict(p))
   def build(parts):return b''.join((old if p['kind']=='source'else target)[p['offset']:p['offset']+p['length']]for p in parts)
   m.req(build(pieces)==target and build(merged)==target,'exact frame compose');result.append(dict(label=f'{family}-r{i-1}-r{i}',old_file=oldname,new_file=newname,old_sha=m.sha(old),target_sha=m.sha(target),old_bytes=len(old),target_bytes=len(target),plain_sha=rec['sources'][i]['sha256'],plain_bytes=rec['sources'][i]['bytes'],unmerged=pieces,merged=merged,reused_bytes=sum(p['length']for p in merged if p['kind']=='source'),literal_bytes=sum(p['length']for p in merged if p['kind']=='literal')))
 print(json.dumps(result,indent=2,sort_keys=True))
if __name__=='__main__':main()
