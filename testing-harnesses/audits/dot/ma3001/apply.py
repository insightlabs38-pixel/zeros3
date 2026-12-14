from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index("func (s *Store) queryChunkRootMembership(")
j=s.index(chr(123)+chr(10),i)+2
s=s[:j]+"""	if w:=ma3001Wave.Load();w!=nil{
		w.entered<-struct{}{}
		<-w.start
	}
"""+s[j:]
i=s.index("func (s *Store) queryChunkRootMembership(")
s=s[:i]+"""type ma3001Barrier struct{
	entered chan struct{}
	start chan struct{}
}
var ma3001Wave atomic.Pointer[ma3001Barrier]

"""+s[i:]
Path(sys.argv[2]).write_text(s)
