from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func repMDReadModelRange(')
j=s.index('func repMDreadMemberRange(',i)
p=s[i:j]
old='out := make([]byte, 0, n)'
assert p.count(old)==1
p=p.replace(old,'''// Work was reserved above. An exactly covered sole operation
    // owns the returned slice; no intermediate concatenation is needed.
    if ma4088Mode&1!=0&&n>0&&len(r.Ops)==1&&r.Ops[0].Size==c.Rep.Size{
        return repMDreadOp(c,&r.Ops[0],off,n)
    }
    '''+old)
s=s[:i]+p+s[j:]
i=s.index('func repMDreadOp(')
j=s.index('// ---- Bounded streaming model analysis',i)
p=s[i:j]
old='plain := make([]byte, (eb-ea)*w)'
assert p.count(old)==1
p=p.replace(old,'''direct:=ma4088Mode&2!=0&&lo-cs==ea*w&&hi-cs==eb*w
        var plain []byte
        if direct{
            first:=len(out)
            out=out[:first+int((eb-ea)*w)]
            plain=out[first:]
        }else{
            plain=make([]byte,(eb-ea)*w)
        }''')
old='out = append(out, plain[lo-cs-ea*w:hi-cs-ea*w]...)'
assert p.count(old)==1
p=p.replace(old,'if !direct{'+old+'}')
b.write_text(s[:i]+p+s[j:])
