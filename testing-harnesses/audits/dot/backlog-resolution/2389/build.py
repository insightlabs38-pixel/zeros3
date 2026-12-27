from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();i=s.index('func (e *rgEval) state(');j=s.index('\n}\n',i)+2;f=s[i:j]
a='case o.kind == rgCDC && e.req[v] > 1:';b='case o.kind == rgCDC && (e.req[v] > 1 || !e.live[v] || nd.extDep > 0):'
assert f.count(a)==1
Path(sys.argv[2]).write_text(s[:i]+f.replace(a,b,1)+s[j:])
# Current state report uses math, fmt or slices? imports selected precisely from body.
import re
imports=[]
for pkg in ('math','fmt','slices','maps','bytes','sort'):
 if re.search(r'\b'+pkg+r'\.',f):imports.append('"'+pkg+'"')
Path(sys.argv[3]).write_text('package main\n'+('import('+ ';'.join(imports)+')\n' if imports else '')+f.replace('func (e *rgEval) state(', 'func (e *rgEval) stockState2389(',1)+'\n')
