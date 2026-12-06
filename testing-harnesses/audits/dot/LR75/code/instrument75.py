from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("type packWindows struct {")
b=s.index("// readAt reads n bytes at off",a)
g=s[a:b]
q='type packWindows struct {'
g=g.replace(q,q+'\n\tlr75id atomic.Uint64\n\tlr75pending atomic.Int64',1)
q='func (w *packWindows) get(path string, off, n int64) ([]byte, error) {'
assert g.count(q)==1
g=g.replace(q,q+'\n\tlr75evt := trace75Begin(w,path,off,n)\n\tdefer trace75End(w,lr75evt)',1)
Path(sys.argv[2]).write_text(s[:a]+g+s[b:])
