import pathlib,json,sys
root=pathlib.Path(sys.argv[1]);rows=[p.relative_to(root).as_posix()for p in sorted(root.rglob('*'))if p.is_file()and p.suffix in('.go','.s')];out=[]
for label,cohort in [('all',rows),('runtime',[k for k in rows if k.startswith('runtime/')]),('archive',[k for k in rows if k.startswith('archive/')])]:
 for n in sorted({1,min(16,len(cohort)),min(128,len(cohort)),min(1024,len(cohort))}):out.append({'scope':label,'changed':n,'keys':cohort[::max(1,len(cohort)//n)][:n]})
print(json.dumps(out,sort_keys=True,separators=(',',':')))
