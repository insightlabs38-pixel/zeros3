from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (g *fgGate) optionalFanout(')
b=s.index('\n}\n',a)+3
v=s[a:b]
x='''		seen := g.seen.Load()
		if seen != last || g.n.Load() > 0 {'''
y='''		seen := g.seen.Load()
		inFlight := g.n.Load()
		recent := seen - last
		if recent != 0 || inFlight > 0 {'''
assert v.count(x)==1
v=v.replace(x,y)
x='''		*narrowed++
		return 1'''
y='''		*narrowed++
		if lr808Reserve && inFlight < 2 && recent < 8 {
			m := min(workers, min(2, max(1, runtime.GOMAXPROCS(0)-2)))
			if m == 2 { lr808TwoWorkerWindows.Add(1) }
			return m
		}
		return 1'''
assert v.count(x)==1
v=v.replace(x,y)
s=s[:a]+'''// LR808 diagnostic receives its schedule policy before the pass.
var lr808Reserve = os.Getenv("LR808_POLICY") == "reserved"
var lr808TwoWorkerWindows atomic.Int64

'''+v+s[b:]
Path(sys.argv[2]).write_text(s)
