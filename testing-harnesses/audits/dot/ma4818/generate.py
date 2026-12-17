"""Factor the tested restore window into the existing namespace batch client."""
from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4818-batch-") as d:
    trial=Path(d)/"trial.go"
    subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/"ma4808/generate.py"),str(a),str(trial)],check=True)
    s=trial.read_text()
def once(x,old,new):
    assert x.count(old)==1,old
    return x.replace(old,new)
i=s.index("func runNamespaceBatches(")
j=s.index("\n// nsBatchStats",i)
before=s[i:j]
sig=before[:before.index("\n\tn := len(sources)")]
after=sig+"""
	return runNamespaceMappedBatches(len(sources), width,
		func(i int) (nsBatchEntry, error) {
			return nsBatchEntry{Source: sources[i], Dest: dests[i]}, errs[i]
		},
		func(items []nsBatchEntry) (nsBatchReply, error) { return c.send(base, items) },
		func(i int, _ nsBatchEntry, out nsBatchOutcome) { settle(i, out) },
		func(i int, _ nsBatchEntry, err error) { fail(i, err) })
}
"""
s=s[:i]+after+s[j:]
i=s.index("func restoreNamespaceBatches(")
j=s.index("\n// replicateAuthorityNamespace",i)
m=s[i:j]
start=m.index("\n\tif restoreMapWindowMA4808 {")
end=m.index("\n\tn := len(show.Entries)",start)
core=m[start:end].split("\n",2)[2].rsplit("\n\t}",1)[0]
core="\n"+"\n".join(line[1:] if line.startswith("\t") else line for line in core.splitlines())+"\n}"
core=core.replace("func(item nsBatchEntry,", "func(_ int, item nsBatchEntry,")
m=m[:start]+core+"\n"
s=s[:i]+m+s[j:]
s=once(s,"\nvar restoreMapWindowMA4808 bool\n\n","""
// runNamespaceMappedBatches keeps exactly the active mapped prefix. Retain
// any unattempted suffix from a partial answer, then extend it to the same
// window the eager planner would have produced. A clean refusal returns the
// original first unsettled index for the existing individual fallback.
""")
s=s.replace("runRestoreMappedMA4808","runNamespaceMappedBatches")
s=once(s,"settle func(nsBatchEntry, nsBatchOutcome), fail func(nsBatchEntry, error)) int {","settle func(int, nsBatchEntry, nsBatchOutcome), fail func(int, nsBatchEntry, error)) int {")
s=once(s,"fail(window[0].item, window[0].err)","fail(pos, window[0].item, window[0].err)")
s=once(s,"settle(items[k], reply.Items[k])","settle(pos+k, items[k], reply.Items[k])")
s=once(s,"for _, item := range items {\n\t\t\t\tfail(item, err)","for j, item := range items {\n\t\t\t\tfail(pos+j, item, err)")
b.write_text(s)
