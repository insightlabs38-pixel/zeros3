from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
a=s.index("func historyRoots(");b=s.index("\n}\n",a)+3
r=s[a:b]
r=r.replace("func historyRoots(","func historyRootsSizesMA4944(",1)
r=r.replace("fn func(uuid []byte, sha [32]byte)","fn func(uuid []byte, sha [32]byte, size int64)",1)
r=r.replace("		if int64(r.uv()) < 0 {","\t\tsize:=int64(r.uv())\n\t\tif size<0{")
r=r.replace("		fn(scratch, sha)","		fn(scratch, sha, size)")
assert r.count("fn(scratch, sha, size)")==1
q.write_text(s+"\n"+r)
