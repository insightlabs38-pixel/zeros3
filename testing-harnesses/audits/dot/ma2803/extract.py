from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('type fgGate struct {')
b=s.index('// Background work gets another bounded slice',a)
s=s[a:b]
a=s.index('// optionalFanout returns')
b=s.index('func (g *fgGate) exit(',a)
s=s[:a]+s[b:]
stock=s.replace('fgGate','stock')
fast=s.replace('fgGate','hint')
fast=fast.replace('waiters int','waiters atomic.Int64')
a=fast.index('func (g *hint) exit(')
b=fast.index('\n}\n',a)+3
fast=fast[:a]+'''func (g *hint) exit() {
	if g.n.Add(-1) == 0 && g.waiters.Load()>0 {
		g.mu.Lock()
		if g.waiters.Load()>0 {
			g.cond.Broadcast()
		}
		g.mu.Unlock()
	}
}
'''+fast[b:]
assert fast.count('g.waiters++')==1 and fast.count('g.waiters--')==1
fast=fast.replace('g.waiters++','g.waiters.Add(1)').replace('g.waiters--','g.waiters.Add(-1)')
Path(dst).write_text('package main\nimport("sync";"sync/atomic";"context";"time")\n'+stock+'\n'+fast+'''
func (g *stock) waiting()int64{g.mu.Lock(); defer g.mu.Unlock();return int64(g.waiters)}
func (g *hint) waiting()int64{return g.waiters.Load()}
''')
