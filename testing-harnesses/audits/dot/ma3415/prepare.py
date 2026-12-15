from pathlib import Path
import re
r=Path(__file__).resolve().parents[1]
imports=set()
bodies=[]
for name in ('ma3392','ma3411','ma3394'):
 s=(r/name/f'{name}_test.go').read_text()
 m=re.match(r'^package main\s+import\s*\((.*?)\)\s*',s,re.S)
 assert m is not None,name
 imports.update(re.findall(r'"([^"]+)"',m[1]))
 bodies.append(s[m.end():].replace(name.upper(),'MA3415'))
(r/'ma3415/ma3415_test.go').write_text('package main\nimport (\n'+''.join(f' "{x}"\n' for x in sorted(imports))+'\n)\n'+'\n'.join(bodies))
