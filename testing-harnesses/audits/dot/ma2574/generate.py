from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("type remoteFills struct");b=s.index("// remoteStore is",a)
body=s[a:b]
old=body.replace("remoteFills","s1StockFills").replace("remoteShutHook","stockShutHook").replace("remoteAdmitHook","stockAdmitHook").replace("remoteCloseGrace","stockCloseGrace")
old=old.replace("closed bool", "inspectionWakes int\n\tclosed bool",1).replace("f.cond.Wait()", "f.cond.Wait()\n\t\tf.inspectionWakes++")
new=old.replace("s1StockFills","s1LeanFills").replace("stockShutHook","leanShutHook").replace("stockAdmitHook","leanAdmitHook").replace("stockCloseGrace","leanCloseGrace")
start='''	if f.active[e]--; f.active[e] == 0 {
		delete(f.active, e)
	}
	f.wake()'''
end='''	if f.active[e]--; f.active[e] == 0 {
		delete(f.active, e)
		f.wake()
	}'''
assert new.count(start)==1
new=new.replace(start,end)
start='''	f.demand--
	f.wake()'''
end='''	f.demand--
	if f.demand == 0 {
		f.wake()
	}'''
assert new.count(start)==1
new=new.replace(start,end)
Path(sys.argv[2]).write_text('package main\nimport("sync";"time";"context")\n'+old+'\n'+new)
