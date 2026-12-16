from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
x='rep.Frontier = append(rep.Frontier, st)'
assert s.count(x)==1
s=s.replace(x,x+'\n ma4218Note(fe,w,st)')
i=s.index('func (g *rgGraph) zn7OptOver(')
j=s.index('// pcGet',i)
p=s[i:j]
x='if err := g.deltaShell(nd, o, ps,'
assert p.count(x)==1
p=p.replace(x,'if !precise {ma4218Synthetic(nd.sha,ps)}\n '+x)
b.write_text(s[:i]+p+s[j:])
