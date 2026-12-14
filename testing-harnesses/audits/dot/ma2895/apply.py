from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
k='func (s *Store) authPath(sha [32]byte) string {\n'
assert s.count(k)==1
s=s.replace(k,'''var ma2895PathFast atomic.Bool

func (s *Store) ma2895AuthPath(sha [32]byte)string{
	var name [2+1+64+5]byte
	hex.Encode(name[3:67],sha[:])
	copy(name[:2],name[3:5])
	name[2]=filepath.Separator
	copy(name[67:],".body")
	return filepath.Join(s.root,"bodies",string(name[:]))
}

'''+k+'''	if ma2895PathFast.Load(){return s.ma2895AuthPath(sha)}
''',1)
Path(sys.argv[2]).write_text(s)
