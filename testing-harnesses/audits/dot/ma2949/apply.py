from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a,b=s.index("func (s *Store) agRegroupLocked("),s.index("// agUngroup writes")
w=s[a:b]
old="\tvar frames [][]byte\n\tvar moved, stale [][32]byte"
assert w.count(old)==1
w=w.replace(old,"\tvar scratch bytes.Buffer\n"+old,1)
old="\t\tdata, err := os.ReadFile(s.authPath(sha))"
new="""		path := s.authPath(sha)
		var data []byte
		var err error
		if ma2949Reuse.Load() {
			data,err = ma2949Read(path,&scratch)
			if scratch.Cap() > 256<<10 {scratch=bytes.Buffer{}}
		} else {
			data,err=os.ReadFile(path)
		}"""
assert w.count(old)==1
w=w.replace(old,new,1)
helper="""var ma2949Reuse atomic.Bool

func ma2949Read(path string, scratch *bytes.Buffer)([]byte,error){
	f,e:=os.Open(path)
	if e!=nil{return nil,e}
	defer f.Close()
	scratch.Reset()
	if _,e=scratch.ReadFrom(f);e!=nil{return nil,e}
	return scratch.Bytes(),nil
}

"""
Path(sys.argv[2]).write_text(s[:a]+helper+w+s[b:])
