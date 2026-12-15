"""Instrument only the actual range splitter in matched experimental binaries."""
from pathlib import Path
import re,subprocess,sys
a,b=map(Path,sys.argv[1:3])
arm=sys.argv[3]
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/"lr908/generate.py"),str(a),str(b),arm],check=True)
s=b.read_text()
assert s.count('\nimport (\n')==1
s=s.replace('\nimport (\n','\nimport (\n"unsafe"\n',1)
i=s.index("func (s *Store) ingestPipelinedTo(")
j=s.index("\nfunc ",i+1)
v=s[i:j]
k=v.index("{")+1
v=v[:k]+"""
    runtime.LockOSThread()
    defer runtime.UnlockOSThread()
    var splitNS,splitBatches int64
    defer func(){lr915CPU.Add(splitNS);lr915Batches.Add(splitBatches)}()
"""+v[k:]
needle=re.compile(r"\n[\t ]*b\.cuts\s*=\s*b\.cuts\[:0\]")
assert len(needle.findall(v))==1
v=needle.sub(lambda m:"\n        splitStart:=lr915ThreadNS()"+m.group(),v)
q="\t\tb.end = off"
assert v.count(q)==1
v=v.replace(q,"""        splitEnd:=lr915ThreadNS()
        if splitStart<0||splitEnd<splitStart{lr915Invalid.Add(1)}else{splitNS+=splitEnd-splitStart;splitBatches++}
"""+q)
s=s[:i]+v+s[j:]+'''
var lr915CPU,lr915Batches,lr915Invalid atomic.Int64

func lr915ThreadNS()int64{
    var t syscall.Timespec
    const threadCPUTimeID=3 // Linux CLOCK_THREAD_CPUTIME_ID
    _,_,errno:=syscall.RawSyscall(syscall.SYS_CLOCK_GETTIME,threadCPUTimeID,uintptr(unsafe.Pointer(&t)),0)
    runtime.KeepAlive(&t)
    if errno!=0{return -1}
    return t.Sec*1000000000+t.Nsec
}
'''
b.write_text(s)
