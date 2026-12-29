"""Exact test-only assembly; no production engine source transformation."""
from pathlib import Path
import re,sys,hashlib
root=Path(sys.argv[1]);out=Path(sys.argv[2])
ns=[3752,3755,3759]
imports=set();common=None;tails=[]
for n in ns:
 p=root/'studies'/str(n)/'regression_test.go';s=p.read_text()
 i=s.index('const mumblingMax3752');j=s.index('type mbCount3752'if n==3752 else 'func TestBacklog')
 core=s[i:j].strip()
 if common is None:common=core
 else:assert core==common,n
 imports.update(re.findall(r'"([^"\n]+)"',s[:i]))
 tails.append(s[j:].strip())
 result=hashlib.sha256(core.encode()).hexdigest()
 print(n,result,hashlib.sha256(tails[-1].encode()).hexdigest())
out.write_text('package main\nimport(\n'+''.join('"'+x+'"\n'for x in sorted(imports))+')\n'+common+'\n\n'+'\n\n'.join(tails)+'\n')
