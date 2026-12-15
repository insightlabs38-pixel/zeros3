from pathlib import Path
import re
r=Path(__file__).resolve().parents[1]
imports=set()
body=[]
for old in ('ma3433','ma3443','ma3457'):
 s=(r/old/f'{old}_test.go').read_text()
 head=re.match(r'^package main\s+import\s*\((.*?)\)\s*',s,re.S)
 assert head is not None,old
 imports.update(re.findall(r'"([^"]+)"',head[1]))
 v=s[head.end():].replace(old,'ma3462').replace(old.upper(),'MA3462')
 body.append(v)
(r/'ma3462'/'ma3462_test.go').write_text('package main\nimport (\n'+''.join(f' "{x}"\n' for x in sorted(imports))+'\n)\n'+'\n'.join(body))
