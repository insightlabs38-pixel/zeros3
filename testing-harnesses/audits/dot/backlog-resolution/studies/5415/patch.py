from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='func (e *nxEncoder) rows(x []uint64, s nxShape) (best nxShape) {\n\tbest = s'
b='// rows consumes the original input workspace: remap has already populated y,\n// and any subsequent refinement or encoding reloads x from its source.\nfunc (e *nxEncoder) rows(s nxShape) (best nxShape) {\n\tx := e.y\n\tbest = s'
assert s.count(a)==1;s=s.replace(a,b)
a='r := make([]uint64, n) // residuals of lag l, at the top of the word'
b='r := e.x[:n] // reuse the now-dead original input for lag residuals'
assert s.count(a)==1;s=s.replace(a,b)
a='r := e.rows(e.y, best)';b='r := e.rows(best)';assert s.count(a)==1;s=s.replace(a,b)
p.write_text(s)
