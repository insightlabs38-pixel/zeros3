"""Test-only differential: reuse per-entry prepare records within the checked ring."""
from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4806-window-") as d:
    base=Path(d)/"window.go"
    subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/"ma4800/generate.py"),str(a),str(base)],check=True)
    s=base.read_text()
q="\tsteps := restoreWindowSlots(n, width)"
assert s.count(q)==1
s=s.replace(q,q+"""
	var records []restoreStep
	if restoreSlabEnabledMA4806 {
		records = make([]restoreStep, len(steps))
	}""")
q="""		st := &restoreStep{key: e.Key, issued: finished, described: make(chan struct{}), ready: make(chan struct{})}
		steps[j%len(steps)] = st"""
assert s.count(q)==1
s=s.replace(q,"""		slot := j % len(steps)
		st := restoreRecordMA4806(records, slot, e.Key, finished)
		steps[slot] = st""")
q="""		steps[slot] = nil
		if width < n-k {"""
assert s.count(q)==1
s=s.replace(q,"""		if records != nil {
			// The prepare goroutine's last access precedes closing ready.
			// Commit and any synchronous rewitness have already returned.
			*st = restoreStep{}
		}
		steps[slot] = nil
		if width < n-k {""")
s+="""

var restoreSlabEnabledMA4806 bool

func restoreRecordMA4806(records []restoreStep, slot int, key string, issued int) *restoreStep {
	var st *restoreStep
	if records == nil {
		st = new(restoreStep)
	} else {
		st = &records[slot]
	}
	*st = restoreStep{key: key, issued: issued, described: make(chan struct{}), ready: make(chan struct{})}
	return st
}
"""
b.write_text(s)
