import json,subprocess,pathlib,tempfile,shutil
base=pathlib.Path('/workspace/scratch/59970b1bf780/zs-checkpoint3781-a');q=json.load(open('studies/3781/out/result.json'))
for x in q:
 r=next(r for r in x['records']if r['target']==13);source=base/str(x['seed'])
 print(subprocess.check_output(['python','studies/3782/restore.py',str(source),r['sha']],text=True).strip())
 with tempfile.TemporaryDirectory() as d:
  dest=pathlib.Path(d)/'frames';shutil.copytree(source,dest)
  old=next(p['path']for p in x['selected']if p['cut']<13);(dest/old).unlink()
  z=subprocess.run(['python','studies/3782/restore.py',str(dest),r['sha']],capture_output=True);assert z.returncode!=0
  print('missing predecessor rejected',x['seed'],old)
