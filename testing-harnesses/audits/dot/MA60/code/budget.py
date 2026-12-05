"""Experimental transaction-aware transition budgets: single-only and joint lanes."""
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
a,b=s.index("func (e *rgEval) localSearch("),s.index("// arborescence starts")
q=s[a:b]
def one(x,y):
    global q
    assert q.count(x)==1,(q.count(x),x)
    q=q.replace(x,y,1)
one("func (e *rgEval) localSearch(part []int32, budget int64) {","""func (e *rgEval) localSearch(part []int32, budget int64) {""")
one('''				if d := e.try(v, o); d < bestD {
					bestD, bestO = d, o
				}''','''				// A single-lane trial mutates then restores, and the best
				// candidate may require one final transition to keep it.
				if e.single && budget-(e.evals-start) < 3 {
					break
				}
				if d := e.try(v, o); d < bestD {
					bestD, bestO = d, o
				}''')
one('''		var trail []int32
		for range grp {''','''		var trail []int32
		build:
		for range grp {''')
one('''					if d := e.try(v, o); d < bj {
						bv, bo, bj = v, o, d
					}''','''					// Always reserve the current trail's rollback plus
					// this trial's two mutations. A possible next committed
					// prefix is sent through its own check below.
					if budget-(e.evals-start) < int64(len(trail))+2 {
						break build
					}
					if d := e.try(v, o); d < bj {
						bv, bo, bj = v, o, d
					}''')
one('''			e.set(bv, bo)
			trail = append(trail, bv)''','''			if budget-(e.evals-start) < int64(len(trail))+2 {
				break
			}
			e.set(bv, bo)
			trail = append(trail, bv)''')
Path(sys.argv[2]).write_text(s[:a]+q+s[b:])
