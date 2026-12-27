from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();i=s.index('func (e *rgEval) oracle(');j=s.index('\n}\n',i)+2;f=s[i:j]
a='best := slices.Clone(e.sel)';b='''// A best selection is restored only for this ordered partition.
	best := make([]int32, len(part))
	for i, v := range part {
		best[i] = e.sel[v]
	}'''
assert a in f;g=f.replace(a,b,1)
g=g.replace('copy(best, e.sel)','for i, v := range part {\n\t\t\t\t\t\tbest[i] = e.sel[v]\n\t\t\t\t\t}',1)
g=g.replace('for _, v := range part {\n\t\te.set(v, best[v])\n\t}','for i, v := range part {\n\t\te.set(v, best[i])\n\t}',1)
assert 'best[v]' not in g
Path(sys.argv[2]).write_text(s[:i]+g+s[j:]);Path(sys.argv[3]).write_text('package main\nimport("math";"slices")\n'+f.replace('func (e *rgEval) oracle(', 'func (e *rgEval) stockOracle2393(',1)+'\n')
