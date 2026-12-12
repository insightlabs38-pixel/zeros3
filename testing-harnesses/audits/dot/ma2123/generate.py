from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) writeSealSegment(');b=s.index('\nfunc ',a+1)
q=s[a:b]
old='if err := ref.verify(make([]byte, 1<<20)); err != nil {'
assert q.count(old)==1
q=q.replace(old,'''// The independent staged-file verifier never needs more buffer
    // than the stored segment body.
    verifyBytes := min(int64(1<<20), m.Size-32)
    if err := ref.verify(make([]byte, max(1, verifyBytes))); err != nil {''')
p.write_text(s[:a]+q+s[b:])
