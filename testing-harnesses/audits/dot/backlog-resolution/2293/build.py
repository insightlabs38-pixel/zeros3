from pathlib import Path
import sys,re
src=Path(sys.argv[1]).read_text()
a='return append([]byte{byte(repIRPred) | p.prof.ID<<4}, e.finish()...), nil'
b='''// finish drops the reserved leading byte. The encoder is private to
    // this unit; transfer ownership of the same backing buffer.
    payload := e.finish()
    out := e.out[:len(payload)+1]
    out[0] = byte(repIRPred) | p.prof.ID<<4
    return out, nil'''
assert src.count(a)==1
Path(sys.argv[2]).write_text(src.replace(a,b))
m=re.search(r'func \(p \*repIRpredictor\) encode\(.*?\n\}',src,re.S)
assert m and a in m.group(0)
Path(sys.argv[3]).write_text('package main\nimport "fmt"\n'+m.group(0).replace(') encode(',') stockEncode2293(',1)+'\n')
