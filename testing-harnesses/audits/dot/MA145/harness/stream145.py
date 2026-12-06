#!/usr/bin/env python3
"""Experimental stream loose bytes only for discard callers; preserve publication wait."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func (s *Store) casReadInternal"); b=s.index("// casReadSpan",a)
x=s[a:b]
x=x.replace("var data []byte\n\t\tvar err error","var data []byte\n        var observed [32]byte\n\t\tvar err error",1)
needle="data, err = os.ReadFile(s.chunkPath(sum))"
assert x.count(needle)==1
x=x.replace(needle,'''if discard {
                observed,err=looseDigest145(s.chunkPath(sum),h)
            } else {
                data,err=os.ReadFile(s.chunkPath(sum))
            }''')
x=x.replace("if got := sha256.Sum256(data); got != sum {","if !discard {observed=sha256.Sum256(data)}\n            if observed != sum {",1)
x+='''// looseDigest145 performs the same full read as the serving path, but the
// final proof only needs the digest. The caller still applies publication
// waits before trusting this result.
func looseDigest145(path string,h *packHandles) (sum [32]byte,err error) {
    f,err:=os.Open(path)
    if err!=nil {return sum,err}
    defer f.Close()
    var fallback [4096]byte
    buf:=fallback[:]
    if h!=nil {
        if h.looseProof==nil {h.looseProof=make([]byte,32<<10)}
        buf=h.looseProof
    }
    digest:=sha256.New()
    for {
        n,e:=f.Read(buf)
        if n>0 {digest.Write(buf[:n])}
        if e==io.EOF {
            digest.Sum(sum[:0])
            return sum,nil
        }
        if e!=nil {return sum,e}
    }
}

'''
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
