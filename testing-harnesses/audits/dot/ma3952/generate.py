from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func verifyMetadataArchive(');j=s.index('func (s *Store) verifyMetadataPages(',i)
p=s[i:j]
x='''body := make([]byte, p.size)
		_, err := f.ReadAt(body, p.at)'''
assert p.count(x)==1
p=p.replace(x,'''// The tree walker decodes keys and objects into owned values
        // before any child read, so the checked frame is reusable.
        body := frame[:p.size]
        _, err := f.ReadAt(body, p.at)''')
b.write_text(s[:i]+p+s[j:])
