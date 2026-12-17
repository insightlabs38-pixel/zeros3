from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
a=s.index('func ma4950Select(')
b=s.index('\n}\n',a)+3
chunk=s[a:b]
old='if o.age == 0 { break }'
assert chunk.count(old)==1
early=chunk.replace('ma4950Select(', 'ma4952Select(', 1).replace(old,'if o.age == 0 || o.live >= 0 && !c.clean(o.size,o.live,o.age) { break }')
q.write_text(s[:b]+'\n\n'+early+s[b:])
