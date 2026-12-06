import pathlib, sys
s=pathlib.Path(sys.argv[1]).read_text();out=pathlib.Path(sys.argv[2])
def fn(name):
 i=s.index('func '+name+'('); return s[i:s.index('\n}',i)+2]
def block(start,end):
 return s[s.index(start):s.index(end)]
code='''package main
import("bytes";"crypto/sha256";"cmp";"slices";"sort";"fmt";"encoding/binary";"errors")
const repDXnumStream=6
var repIXErrFormat=errors.New("idxref: format")
'''
code+=fn("repIXbad")+"\n"+fn("repSSuvLen")+"\n"+block("type repIXIdentity", "// ClassIndex names")
code+=block("type repIXclassHandle","// RefRec")
code+=fn("repDXSplitComp")+"\n"+'func repDXidxErr(e error) error { return e }\n'
out.write_text(code)
