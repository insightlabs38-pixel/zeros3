#!/usr/bin/env python3
import re
import sys
from pathlib import Path
src,dst=map(Path,sys.argv[1:])
s=src.read_text().replace("MA4226","MA4238").replace("all three signed current and direct archived controls","signed original and restored current plus direct archived controls")
def one(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
one('[]string{"stock", "fresh", "reuse", "fresh16", "reuse16"}','[]string{"stock","reuse","carry","fresh16","carry16"}')
one('mode == "fresh16" || mode == "reuse16"','mode == "fresh16" || mode == "reuse16" || mode=="carry16"')
one('defer ma4226Mode.Store(0)','''if mode=="carry"||mode=="carry16"{ma4226Mode.Store(3)}
                    defer ma4226Mode.Store(0)''')
one('for i, v := range versions {\n\t\t\t\t\t\tvar m manifestV1',
'''for i := range len(versions)+1 {
                        var v []byte
                        if i<=last {v=versions[i]}else{v=versions[1]}
                        var m manifestV1''')
one('if i == last {\n\t\t\t\t\t\t\t_, m, e = l.s.HeadObject("b", key)',
'''if i>last {
                            _,m,e=l.s.RestoreObjectVersion("b",key,old[1].versionID)
                        } else if i==last {
                            _,m,e=l.s.HeadObject("b",key)''')
one('componentIDs := map[[32]byte]bool{}','''if i>last&&!zn{t.Fatal("restored current body no longer the numeric target",family,mode)}
                        componentIDs := map[[32]byte]bool{}''')
s,n=re.subn(r"if i == last \{(\n[\t ]*if width == len\(v\) \{)",r"if i >= last {\1",s)
assert n==1
one('MA4238 cache family=%s mode=%s width=%d','MA4238 cache family=%s mode=%s index=%d width=%d')
one('family, mode, width, baseBytes, rawCalls, input, calls, ma4226High.Load()','family,mode,i,width,baseBytes,rawCalls,input,calls,ma4226High.Load()')
dst.write_text(s)
