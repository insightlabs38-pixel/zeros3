from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
p=s.index('func (s *Store) casReadWin(')
q=s.index('\n}\n',p)+3
f=s[p:q]
old='''		if rec, err := w.get(st.packs[loc.pack].path, int64(loc.off)-e.recHdr(), e.recHdr()+int64(loc.stored)); err == nil {'''
new='''		quantum := int64(packWindowBytes)
		// Small raw local records need little read-around; preserve the
		// existing quantum for other codecs, sizes and remote-capable stores.
		if loc.codec == packCodecRaw && loc.stored <= 256 && remoteBodyCount.Load() == 0 {
			quantum = 16 << 10
		}
		if rec, err := w.getSized(st.packs[loc.pack].path, int64(loc.off)-e.recHdr(), e.recHdr()+int64(loc.stored), quantum); err == nil {'''
assert f.count(old)==1
s=s[:p]+f.replace(old,new)+s[q:]
p=s.index('func (w *packWindows) get(')
q=s.index('\n}\n',p)+3
f=s[p:q]
o='func (w *packWindows) get(path string, off, n int64) ([]byte, error) {'
n=o+'''
	return w.getSized(path, off, n, packWindowBytes)
}

func (w *packWindows) getSized(path string, off, n, quantum int64) ([]byte, error) {'''
assert f.count(o)==1 and f.count('start := off &^ (packWindowBytes - 1)')==1
f=f.replace(o,n).replace('start := off &^ (packWindowBytes - 1)','start := off &^ (quantum - 1)').replace('end := max(start+packWindowBytes, off+n)','end := max(start+quantum, off+n)')
Path(dst).write_text(s[:p]+f+s[q:])
