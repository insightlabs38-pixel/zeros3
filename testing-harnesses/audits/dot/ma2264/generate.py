from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2248/generate.py',str(p)],check=True)
s=p.read_text()
mark='func (r *authRoots) len() int {'
assert s.count(mark)==1
helper='''// The list has already been sorted by UUID. Stable duplicate identities can
// share one manifest visit; different digest claims are never collapsed.
func (r *authRoots) ma2264CompactEqual(){
 r.refs=slices.CompactFunc(r.refs,func(a,b authRootRef) bool{
  return a.sha==b.sha && bytes.Equal(r.arena[a.off:a.off+uint32(a.n)],r.arena[b.off:b.off+uint32(b.n)])
 })
}

'''
p.write_text(s.replace(mark,helper+mark))
