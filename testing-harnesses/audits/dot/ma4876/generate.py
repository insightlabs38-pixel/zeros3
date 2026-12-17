from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4876-verified-compact-") as d:
    f=Path(d)/"trial.go"
    prior=Path(__file__).resolve().parent.parent/"ma4870/generate.py"
    subprocess.run([sys.executable,str(prior),str(a),str(f)],check=True)
    s=f.read_text()
q="""	if fast!=nil {
		if emitCompactLiveDescribeMA4870(w,reply,fast){return}"""
assert s.count(q)==1
s=s.replace(q,"""	if fast!=nil {
		// Null is an internal header sentinel only, never the wire value
		// of chunks. The stream writes the exact non-nil JSON array.
		reply.Chunks=nil
		if emitCompactLiveDescribeMA4870(w,reply,fast){return}""")
i=s.index("func emitCompactLiveDescribeMA4870")
q='w.Header().Set("Content-Type", "application/json")'
assert s[i:].count(q)==1
s=s[:i]+s[i:].replace(q,"compactWritesMA4876.Add(1)\n\t"+q)
s+="\nvar compactWritesMA4876 atomic.Int64\n"
b.write_text(s)
