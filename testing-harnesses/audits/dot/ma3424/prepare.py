from pathlib import Path
import re
r=Path(__file__).resolve().parents[1]
imports=set()
body=[]
for old in ('ma3396','ma3416'):
 s=(r/old/f'{old}_test.go').read_text()
 match=re.match(r'^package main\s+import\s*\((.*?)\)\s*',s,re.S)
 assert match is not None,(old,s[:80])
 imports.update(re.findall(r'"([^"]+)"',match[1]))
 v=s[match.end():].replace(old,'ma3424').replace(old.upper(),'MA3424')
 body.append(v)
(r/'ma3424'/'ma3424_test.go').write_text('package main\nimport (\n'+''.join(f' "{x}"\n' for x in sorted(imports))+'\n)\n'+'\n'.join(body))
