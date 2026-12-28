from pathlib import Path
import difflib
base=Path('/tmp/zs-base235/zeros3.go').read_text()
s=base
def replace(old,new):
 global s
 assert s.count(old)==1,(old,s.count(old))
 s=s.replace(old,new,1)
replace('gen  atomic.Uint64\n\n\t// DF82:', '''gen  atomic.Uint64

	negativeMu sync.RWMutex
	negativeGen uint64
	negative map[[32]byte]struct{}
	negativeOrder [][32]byte
	negativeNext int

	// DF82:''')
replace('// authLoad returns the committed record for a content SHA-256, nil when none.',Path('studies/2623/absence.go.part').read_text()+'\n// authLoad returns the committed record for a content SHA-256, nil when none.')
a=s.index('func (s *Store) authOpenServedFor(')
b=s.index('\nfunc ',a+1)
part=s[a:b]
assert part.count('rec, err := s.authLoad(sha)')==1
part=part.replace('rec, err := s.authLoad(sha)','rec, err := s.authServeRecord(sha, bg)')
s=s[:a]+part+s[b:]
Path('studies/2623/native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
