"""Instrument only the actual range splitter in matched experimental binaries."""
from pathlib import Path
import re,subprocess,sys
a,b=map(Path,sys.argv[1:3])
arm=sys.argv[3]
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/"lr908/generate.py"),str(a),str(b),arm],check=True)
s=b.read_text()
i=s.index("func (s *Store) ingestPipelinedTo(")
j=s.index("\nfunc ",i+1)
v=s[i:j]
k=v.index("{")+1
v=v[:k]+"""
    runtime.LockOSThread()
    defer runtime.UnlockOSThread()
    var splitUS,splitBatches int64
    defer func(){lr915CPU.Add(splitUS);lr915Batches.Add(splitBatches)}()
"""+v[k:]
needle=re.compile(r"\n[\t ]*b\.cuts\s*=\s*b\.cuts\[:0\]")
assert len(needle.findall(v))==1
v=needle.sub(lambda m:"\n        splitStart:=lr915ThreadUS()"+m.group(),v)
q="\t\tb.end = off"
assert v.count(q)==1
v=v.replace(q,"""        splitEnd:=lr915ThreadUS()
        if splitStart<0||splitEnd<splitStart{lr915Invalid.Add(1)}else{splitUS+=splitEnd-splitStart;splitBatches++}
"""+q)
s=s[:i]+v+s[j:]+'''
var lr915CPU,lr915Batches,lr915Invalid atomic.Int64

func lr915ThreadUS()int64{
    var u syscall.Rusage
    if syscall.Getrusage(syscall.RUSAGE_THREAD,&u)!=nil{return -1}
    return u.Utime.Sec*1000000+u.Utime.Usec+u.Stime.Sec*1000000+u.Stime.Usec
}
'''
b.write_text(s)
