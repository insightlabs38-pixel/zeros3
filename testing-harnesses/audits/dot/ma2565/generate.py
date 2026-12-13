from pathlib import Path
import sys
p=Path(sys.argv[1]).read_text()
a=p.index("type remoteFills struct"); b=p.index("// remoteStore is",a)
body=p[a:b]
body=body.replace("epoch  uint64","epoch  uint64\n\twake int").replace("\t\tf.cond.Wait()","\t\tf.cond.Wait()\n\t\tf.wake++")
assert body.count("f.wake++")==1
x=body.replace("remoteFills","stockFills")
y=body.replace("remoteFills","leanFills")
start='''	if f.active[e]--; f.active[e] == 0 {
		delete(f.active, e)
	}
	if f.cond != nil {
		f.cond.Broadcast()
	}'''
end='''	if f.active[e]--; f.active[e] == 0 {
		delete(f.active, e)
		// A partial completion cannot unblock any epoch waiter.
		if f.cond != nil {
			f.cond.Broadcast()
		}
	}'''
assert y.count(start)==1
y=y.replace(start,end)
start='''	if f.cond == nil {
		f.cond = sync.NewCond(&f.mu)
	}
	e := f.epoch
	f.epoch++'''
end='''	e := f.epoch
	f.epoch++
	if len(f.active) == 0 {
		return
	}
	if f.cond == nil {
		f.cond = sync.NewCond(&f.mu)
	}'''
assert y.count(start)==1
y=y.replace(start,end).replace("pending = pending || k <= e","if k <= e { pending = true; break }")
Path(sys.argv[2]).write_text('package main\nimport "sync"\n'+x+'\n'+y)
