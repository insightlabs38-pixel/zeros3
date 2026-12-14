from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
m="var ma3000ReuseDescriptor atomic.Bool"
assert s.count(m)==1
s=s.replace(m,m+"\nvar ma3008Tight atomic.Bool")
m='''if cap(*scratch) < 256<<10 {
				*scratch = make([]byte, 256<<10)
			}
			frame, _, err = hashBoundedFileWithScratch(path, limit, (*scratch)[:256<<10])'''
assert s.count(m)==1
s=s.replace(m,'''n:=256<<10
			if ma3008Tight.Load(){n=metaPageLimit+1}
			if cap(*scratch)<n {*scratch=make([]byte,n)}
			frame,_,err=hashBoundedFileWithScratch(path,limit,(*scratch)[:n])''',1)
Path(sys.argv[2]).write_text(s)
