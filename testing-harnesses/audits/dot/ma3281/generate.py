from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:])
s=a.read_text()
start=s.index("func (r *remoteStore) hedge(")
end=s.index("type remoteHedgeKey",start)
body=s[start:end]
i=body.index("\tready := make(chan struct{})")
j=body.index("\n\tfor tries",i)
old=body[i:j]
assert old.count("close(ready)")==1
new="""\tvar ready <-chan struct{}
    if ma3281OneReady.Load() && len(pend)==1 {
        ready = pend[0].ready
    } else {
        done := make(chan struct{})
        ready=done
"""+old[old.index("\tstop :="):].replace("close(ready)","close(done)")+"\n    }"
b.write_text(s[:start]+"var ma3281OneReady atomic.Bool\n\n"+body[:i]+new+body[j:]+s[end:])
