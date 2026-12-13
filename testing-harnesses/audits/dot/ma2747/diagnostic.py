from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) agAppendHooks(')
b=s.index('\n}\n',a)+3
v=s[a:b]
lo=v.index('\t\toff := g.end\n')
i=v.index('\t\tfor len(frames)',lo)
j=v.index('\n\t\tif err := s.agWrite(',i)
old=v[i:j]
new='''		var one [1]agEnt
		if ma2747Borrow && (len(frames) == 1 || off+int64(len(frames[0]))+int64(len(frames[1])) > agTargetBytes) {
			fr := frames[0]
			kind, p, n, ok := agParse(fr)
			if ok && n == int64(len(fr)) {
				one[0] = agEnt{agFrameSHA(kind, p), agLoc{g.seq, off, n, kind}}
				buf, ents = fr, one[:]
				off += n
				frames = frames[1:]
				ma2747Borrowed.Add(1)
			}
		}
		if len(ents) == 0 {
'''+old+'''
		}'''
v=v[:i]+new+v[j:]
s=s[:a]+'''var ma2747Borrow = os.Getenv("MA2747_MODE") == "borrow"
var ma2747Borrowed atomic.Int64

'''+v+s[b:]
Path(sys.argv[2]).write_text(s)
