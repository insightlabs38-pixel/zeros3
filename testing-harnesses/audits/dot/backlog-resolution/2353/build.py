from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
old=s
out=[]
for func,name in [("whole","stockWhole2353"),("putRun","stockPutRun2353")]:
 i=s.index("func (c *streamStateClient) "+func+"(");j=s.index("\n}",i)+2
 f=s[i:j];assert f.count("parseStateRunIndex(r, b[r.IndexAt:])")==1
 out.append(f.replace("func (c *streamStateClient) "+func+"(", "func (c *streamStateClient) "+name+"(",1))
 new=f.replace("ix, err := parseStateRunIndex(r, b[r.IndexAt:])","// The cached first-key slices must not retain the whole run buffer.\n\tix, err := parseStateRunIndex(r, bytes.Clone(b[r.IndexAt:]))",1)
 s=s[:i]+new+s[j:]
assert old!=s
Path(sys.argv[2]).write_text(s)
Path(sys.argv[3]).write_text('package main\nimport("bytes";"context";"crypto/sha256";"encoding/hex";"fmt")\n'+"\n".join(out)+"\n")
