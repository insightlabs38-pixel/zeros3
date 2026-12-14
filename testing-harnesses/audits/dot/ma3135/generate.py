from pathlib import Path
import sys
owner=Path(sys.argv[1]).read_text()
a=owner.index('func (g *rgGraph) cdcOpt(')
b=owner.index('\n}\n',a)+3
stock=owner[a:b]
assert stock.count('g.s.casStat(p.SHA)')==2
stock=stock.replace('g.s.casStat(p.SHA)','ma3135Stat(g.s,p.SHA)')
old='''		} else if n, err := ma3135Stat(g.s,p.SHA); err != nil || n != p.Len {
			if !seen[id] {
				o.write += g.cphys[id]
			}
		}'''
new='''		} else if !ma3135Enabled || !seen[id] {
			if n, err := ma3135Stat(g.s,p.SHA); (err != nil || n != p.Len) && !seen[id] {
				o.write += g.cphys[id]
			}
		}'''
assert stock.count(old)==1
stock=stock.replace(old,new)
header='''
var ma3135Enabled bool
var ma3135Calls atomic.Int64
func ma3135Stat(s *Store,id [32]byte)(int64,error) {
    ma3135Calls.Add(1)
    return s.casStat(id)
}
'''
Path(sys.argv[2]).write_text(owner[:a]+header+stock+owner[b:])
