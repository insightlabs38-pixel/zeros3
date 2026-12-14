from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def subst(old,new):
 global s
 assert s.count(old)==1,(old,s.count(old))
 s=s.replace(old,new)
a,b=s.index("func hashBoundedFile("),s.index("\nfunc (s *Store) writeJournalPartPages")
q=s[a:b]
alias=q.replace("func hashBoundedFile(path string, limit int64)","func hashBoundedFileWithScratch(path string, limit int64, buf []byte)",1)
assert alias.count("make([]byte, 256<<10)")==1
alias=alias.replace("make([]byte, 256<<10)","buf")
s=s[:b]+'\n'+alias+s[b:]
subst('var ma2999Mode atomic.Int32','var ma2999Mode atomic.Int32\nvar ma3000ReuseDescriptor atomic.Bool')
subst('frame, _, err := hashBoundedFile(path, limit)', '''var frame [32]byte
		var err error
		if scratch!=nil && ma3000ReuseDescriptor.Load() {
			if cap(*scratch)<256<<10 {*scratch=make([]byte,256<<10)}
			frame, _, err=hashBoundedFileWithScratch(path,limit,(*scratch)[:256<<10])
		} else {
			frame, _, err=hashBoundedFile(path,limit)
		}''')
subst('buf = *scratch','buf = (*scratch)[:metaPageLimit+1]')
Path(sys.argv[2]).write_text(s)
