from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func (r *remoteStore) hedge(")
j=s.index("type remoteHedgeKey",i)
p=s[i:j]
assert p.count("for _, pg := range pages {")==1
p=p.replace("for _, pg := range pages {","for ix, pg := range pages {")
k="""		pend = append(pend, pg)
"""
assert p.count(k)==1
p=p.replace(k,"""        if ma3290Borrow.Load() {
            // A later append must copy, not overwrite a ready hole in
            // the caller's page vector. This view is capacity-clamped.
            if len(pend)==0{
                pend=pages[ix:ix+1:ix+1]
            }else{
                pend=append(pend,pg)
            }
        }else{
            pend=append(pend,pg)
        }
""")
b.write_text(s[:i]+"var ma3290Borrow atomic.Bool\n\n"+p+s[j:])
