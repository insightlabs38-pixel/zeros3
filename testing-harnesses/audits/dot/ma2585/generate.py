from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func syncDirectoryWindows(");b=s.index("\n}\n",a)+3
old=s[a:b]
needle="\t\tprevious = runDirSyncWindow(w, caps, previous)"
assert old.count(needle)==1
new=old.replace(needle,needle+'''
		// A completed job needs only its result and reporting identity.
		// Its scanner and transfer readers have finished at this point.
		for _, job := range w.jobs {
			job.plan = syncPlan{}
			job.before = nil
		}''')
Path(sys.argv[2]).write_text(s[:a]+new+s[b:])
# Instrument only the independent comparison source; deliver product
# patch above without a test hook or an alternative pipeline.
start=new.index("{")+1
test=new[:start]+'''
	if ma2585UseStock.Load() {
		ma2585OriginalWindows(jobs,disc)
		return
	}
'''+new[start:]
hook="\n\t}\n}"
assert old.endswith(hook+"\n") and test.endswith(hook+"\n")
old=old.replace("func syncDirectoryWindows(","func ma2585OriginalWindows(",1)
event='''
		if ma2585Observe != nil {
			ma2585Observe(w.jobs)
		}'''
old=old[:-(len(hook)+1)]+event+old[-(len(hook)+1):]
test=test[:-(len(hook)+1)]+event+test[-(len(hook)+1):]
Path(sys.argv[3]).write_text(s[:a]+test+s[b:])
Path(sys.argv[4]).write_text('package main\nimport("runtime";"os";"fmt";"sync/atomic")\nvar ma2585UseStock atomic.Bool\nvar ma2585Observe func([]*dirSyncJob)\n'+old)
