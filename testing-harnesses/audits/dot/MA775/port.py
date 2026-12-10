from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:]);s=src.read_text()
i=s.index('func verifyMetadataArchive(');j=s.index('func (s *Store) verifyMetadataPages(',i)
sub=s[i:j]
old='		body := make([]byte, p.size)\n\t\t_, err := f.ReadAt(body, p.at)'
new='''		// The first pass is complete, and the walker owns decoded values
		// before reading another raw frame.
		body := frame[:p.size:p.size]
		_, err := f.ReadAt(body, p.at)'''
assert sub.count(old)==1
dst.write_text(s[:i]+sub.replace(old,new)+s[j:])
