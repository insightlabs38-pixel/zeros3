from pathlib import Path
import json
p=Path(__file__).resolve().parent/'raw';out=[]
for pp in sorted(p.glob('*.log')):
 v=list(map(json.loads,pp.open()));assert len(v)==9,(pp,len(v))
 t={x['projection']:x for x in v};assert t[0]['body']==134752
 mode,rows=pp.stem.split('-')
 out.append({'mode':mode,'rows':int(rows),'file_bytes':t[0]['object'],
  'six':{'requests':t[6]['requests'],'bytes':t[6]['body']},
  'eight':{'requests':t[8]['requests'],'bytes':t[8]['body']}})
print(json.dumps(out,indent=2))
