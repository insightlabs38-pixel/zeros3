from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (g *rgGraph) cdcOpt(')
b=s.index('\n}\n',a)+3
stock=s[a:b]
cand=stock
p='''		id, ok := g.cid[p.SHA]
		if !ok {'''
assert cand.count(p)==1
cand=cand.replace(p,'''        id, ok := g.cid[p.SHA]
        already := ok && seen[id]
        if !ok {''',1)
p='''		} else if n, err := g.s.casStat(p.SHA); err != nil || n != p.Len {
			if !seen[id] {
				o.write += g.cphys[id]
			}
		}'''
q='''        } else if !already {
            if n, err := g.s.casStat(p.SHA); err != nil || n != p.Len {
                o.write += g.cphys[id]
            }
        }'''
assert cand.count(p)==1
cand=cand.replace(p,q,1)
assert cand.count('if !seen[id] {')==1
cand=cand.replace('if !seen[id] {','if !already {',1)
Path(sys.argv[2]).write_text(s[:a]+cand+s[b:])
Path(sys.argv[3]).write_text('package main\n\n'+stock.replace('cdcOpt(', 'ma3145OwnerCDC(',1)+'\n')
