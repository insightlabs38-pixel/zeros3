import pathlib,sys,subprocess,tempfile
out=pathlib.Path(sys.argv[1])
for mode in ('full','selected'):
 for s in ('base','left-checkpoint','right-checkpoint'):
  with tempfile.TemporaryDirectory() as dest:
   r=subprocess.run(['python','studies/3786/restore.py',str(out/mode),s,dest],capture_output=True,text=True)
   if mode=='selected' and s=='base':
    assert r.returncode!=0 and 'unavailable' in r.stderr;print(mode,s,'explicit unavailable');continue
   assert r.returncode==0,r.stderr
   q=subprocess.check_output(['python','studies/3747/verify.py','studies/3747/out/producer.json',s,dest],text=True);print(mode,s,q.strip())
