from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (g *fgGate) optionalFanout(')
b=s.index('\n}\n',a)+3
v=s[a:b]
x='''	last := g.seen.Load()
	quiet := 2'''
y='''	last := g.seen.Load()
	lastAt := time.Now()
	quiet := 2'''
assert v.count(x)==1
v=v.replace(x,y)
x='''		seen := g.seen.Load()
		if seen != last || g.n.Load() > 0 {'''
y='''		seen := g.seen.Load()
		inFlight := g.n.Load()
		now := time.Now()
		delta := now.Sub(lastAt)
		lastAt = now
		recent := seen-last
		if recent != 0 || inFlight > 0 {'''
assert v.count(x)==1
v=v.replace(x,y)
x='''		*narrowed++
		return 1'''
y='''		*narrowed++
		// Bounded experimental relaxation; demanding windows stay serial.
		if lr809Reserve && inFlight < 2 && float64(recent) <= 1300*delta.Seconds() {
			return min(workers, min(2, max(1, runtime.GOMAXPROCS(0)-2)))
		}
		return 1'''
assert v.count(x)==1
v=v.replace(x,y)
s=s[:a]+'''var lr809Reserve = os.Getenv("LR809_POLICY") == "reserved"
var lr809StageWorkers [5]atomic.Int64

'''+v+s[b:]
x='''		if tmpl != nil && tmpl.fanout != nil && tmpl.fanout(workers) == 1 {
			// Narrowed: encode in the stage goroutine, not ahead of it,
			// so the pass occupies one core.
			ch <- window{lo, prepare(lo, hi, 1)}
			return ch
		}
		go func() { ch <- window{lo, prepare(lo, hi, workers)} }()'''
y='''		budget := workers
		if tmpl != nil && tmpl.fanout != nil {
			budget = max(1, min(workers, tmpl.fanout(workers)))
		}
		lr809StageWorkers[min(budget,4)].Add(1)
		if budget == 1 {
			// Narrowed: preserve the original non-overlapped one-worker path.
			ch <- window{lo, prepare(lo, hi, 1)}
			return ch
		}
		go func() { ch <- window{lo, prepare(lo, hi, budget)} }()'''
assert s.count(x)==1
s=s.replace(x,y)
Path(sys.argv[2]).write_text(s)
