from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) agRewrite(')
z=s.index('\n}\n',a)+3
v=s[a:z]
x='''	var frames [][]byte
	var legacy [][32]byte
	for _, g := range victims {
		b, err := io.ReadAll(io.NewSectionReader(g.f, 0, g.end))
		if err != nil {'''
y='''	var frames [][]byte
	var legacy [][32]byte
	var scratch bytes.Buffer
	compactBodies := ma2745CompactBodies && len(victims) > 1
	for i, g := range victims {
		var b []byte
		var err error
		r := io.NewSectionReader(g.f, 0, g.end)
		if compactBodies {
			scratch.Reset()
			_, err = scratch.ReadFrom(r)
			b = scratch.Bytes()
		} else {
			b, err = io.ReadAll(r)
		}
		if err != nil {'''
assert v.count(x)==1
v=v.replace(x,y)
x='''		for _, e := range ents {
			x.mu.RLock()'''
y='''		first, kept := len(frames), 0
		for _, e := range ents {
			x.mu.RLock()'''
assert v.count(x)==1
v=v.replace(x,y)
x='''			frames = append(frames, b[e.loc.off:e.loc.off+e.loc.n])
			rep.BytesCopied += e.loc.n
		}
	}'''
y='''			frames = append(frames, b[e.loc.off:e.loc.off+e.loc.n])
			rep.BytesCopied += e.loc.n
			kept += int(e.loc.n)
		}
		if compactBodies && kept > 0 && i+1 < len(victims) {
			// Keep only deciding bytes before the full-group scratch is
			// reused. The final group's buffer is not reused again.
			compact := make([]byte, kept)
			at := 0
			for j := first; j < len(frames); j++ {
				end := at+copy(compact[at:], frames[j])
				frames[j] = compact[at:end:end]
				at = end
			}
		}
	}'''
assert v.count(x)==1
v=v.replace(x,y)
x='''	if len(frames) > 0 {
		if err := s.agAppend(frames, nil);'''
y='''	if len(frames) > 0 {
		fireTestHook("ma2745-before-copy")
		if err := s.agAppend(frames, nil);'''
assert v.count(x)==1
v=v.replace(x,y)
s=s[:a]+'''var ma2745CompactBodies = os.Getenv("MA2745_MODE") == "compact"

'''+v+s[z:]
Path(sys.argv[2]).write_text(s)
