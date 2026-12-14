from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func (r *remoteStore) hedge(")
j=s.index("// hedgeDelay",i)
p=s[i:j]
k="for _, pg := range pages {"
assert p.count(k)==1
p=p.replace(k,"for ix, pg := range pages {")
k="\t\tpend = append(pend, pg)"
assert p.count(k)==1
p=p.replace(k,"""        if len(pages)==1{
            // Clamp capacity so a second pending pointer does not
            // overwrite a ready page in the caller's vector.
            pend=pages[ix:ix+1:ix+1]
        }else{
            pend=append(pend,pg)
        }""")
a0=p.index("\tready := make(chan struct{})")
b0=p.index("\n\tfor tries",a0)
relay=p[a0:b0]
assert relay.count("close(ready)")==1
p=p[:a0]+"""    var ready <-chan struct{}
    if len(pend)==1 {
        ready=pend[0].ready
    }else{
        done:=make(chan struct{})
        ready=done
"""+relay[relay.index("\tstop :="):].replace("close(ready)","close(done)")+"\n    }"+p[b0:]
b.write_text(s[:i]+p+s[j:])
