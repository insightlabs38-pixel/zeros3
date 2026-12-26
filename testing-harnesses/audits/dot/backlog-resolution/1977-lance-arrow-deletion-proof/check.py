import json,pathlib,subprocess
p=pathlib.Path('/tmp/zs-resume/studies/1975')
rows=json.load(open(p/'results.json'))['snapshots']+json.load(open(p/'bitmap-results.json'))
seen=set()
for r in rows:
 for x in r['deletions']:
  key=(r['case'],x['where'])
  if key in seen:continue
  seen.add(key);physical=next(f['physical_rows'] for f in r['fragments'] if f['id']==x['fragment'])
  a=subprocess.run(['/tmp/zs-resume/studies/1977/out/arrow-check',str(p/'data'/r['case']/x['where']),str(physical),str(x['count'])],capture_output=True,text=True)
  print(key,a.returncode,a.stdout.strip(),a.stderr.strip())
  if a.returncode:raise SystemExit(1)
print('distinct deletion files',len(seen))
