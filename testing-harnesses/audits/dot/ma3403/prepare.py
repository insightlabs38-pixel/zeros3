from pathlib import Path
import re
r=Path(__file__).resolve().parents[1]
imports=set()
bodies=[]
for old in ('ma3385','ma3390'):
 s=(r/old/f'{old}_test.go').read_text()
 m=re.match(r'^package main\s+import\s*\((.*?)\)\s*',s,re.S)
 assert m is not None
 imports.update(re.findall(r'"([^"]+)"',m[1]))
 body=s[m.end():].replace(old,'ma3403').replace(old.upper(),'MA3403')
 if old=='ma3385':body=body.replace('TestMA3403WarmNegotiations','TestMA3403NegotiationWire')
 # The standalone benchmark isn't part of this combined gate.
 if old=='ma3390':body=body[:body.index('var ma3403Frame')]
 bodies.append(body)
(r/'ma3403'/'ma3403_test.go').write_text('package main\nimport (\n'+''.join(f' "{x}"\n' for x in sorted(imports))+'\n)\n'+'\n'.join(bodies))
