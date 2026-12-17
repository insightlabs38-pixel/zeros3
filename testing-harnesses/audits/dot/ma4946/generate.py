"""Compose the size-callback path before a single pristine owner stamp."""
from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
a=s.index("func historyRoots(");b=s.index("\n}\n",a)+3
o=s[a:b]; head=o.split("\n",1)[0]
m=o.replace("func historyRoots(","func historyRootsWithSize(",1)
m=m.replace("fn func(uuid []byte, sha [32]byte)","fn func(uuid []byte, sha [32]byte,size int64)",1)
m=m.replace("		if int64(r.uv()) < 0 {","\t\tsize:=int64(r.uv())\n\t\tif size<0{")
m=m.replace("		fn(scratch, sha)","		fn(scratch, sha, size)")
assert m.count("fn(scratch, sha, size)")==1
compat=head+"""
    return historyRootsWithSize(payload, scratch, strs, func(uuid []byte, sha [32]byte, _ int64){fn(uuid,sha)})
}
"""
s=s[:a]+compat+"\n"+m+s[b:]
for legacy,next in [
 ("historyRoots(payload, *scratch, strs, func([]byte, [32]byte) {})",
  "historyRootsWithSize(payload, *scratch, strs, func([]byte, [32]byte,int64) {})"),
 ("historyRoots(hist.payload, scratch, strs, func(uuid []byte, sha [32]byte) {",
  "historyRootsWithSize(hist.payload, scratch, strs, func(uuid []byte, sha [32]byte,_ int64) {")]:
    assert s.count(legacy)==1
    s=s.replace(legacy,next)
a=s.index("func (s *Store) statsWholeHistoryTotals")
b=s.index("\n}\n",a)+3
m=s[a:b]
o="""    defer release()
    for v.next(){
        list,err:=v.value()"""
v="""    defer release()
    var names [64]byte
    scratch:=names[:0]
    for v.next() {
        if v.from<0 {
            var rows,sz int64
            out,err:=historyRootsWithSize(v.payload,scratch[:0],v.base.t.g.strs,func(_ []byte,_ [32]byte,size int64){rows++;sz+=size})
            scratch=out
            if err==nil{n+=rows;b+=sz;continue}
            // Exact errors and older accepted rows still use the typed decoder.
        }
        list,err:=v.value()"""
assert m.count(o)==1
q.write_text(s[:a]+m.replace(o,v)+s[b:])
