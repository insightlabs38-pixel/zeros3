import re
import subprocess
from pathlib import Path
p=Path(__file__).resolve().parent
r=p.parent
s=(r/'ma1161/df70-prefetch-cache-accounting.patch').read_text()
sections=re.split(r'(?m)(?=^@@ -)',s)
keep=[sections[0]]
for h in sections[1:]:
 if re.search(r'(?m)^ // BEGIN rgProducer(?:Source|Sums)$',h):
  for line in h.splitlines()[1:]:
   if line.startswith(('+','-')):
    assert re.match(r'''^[+-](?:const rgProducerSource = "[0-9a-f]+"|\s*'[A-Z]':\s*"[0-9a-f]+",?\s*)$''',line),line
 else:
  keep.append(h)
(p/'src/zeros3.go').write_bytes((r/'ma1153/src/zeros3.go').read_bytes())
subprocess.run(['patch','--batch','--fuzz=0','-p1','-d',str(p/'src')],input=''.join(keep),text=True,check=True)
t=(r/'ma1153/src/ma1153_test.go').read_text()
t=t.replace('TestMA1150','TestMA1162')
assert t.count('fallback := l.s.rep.fallbacks.Load()')==1
t=t.replace('fallback := l.s.rep.fallbacks.Load()','fallback := l.s.rep.fallbacks.Load()\n authFallback:=l.s.auth.fallbacks.Load()',1)
t=t.replace('if l.s.rep.fallbacks.Load() != fallback {','if l.s.rep.fallbacks.Load() != fallback||l.s.auth.fallbacks.Load()!=authFallback {',1)
(p/'src/ma1162_test.go').write_text(t)
