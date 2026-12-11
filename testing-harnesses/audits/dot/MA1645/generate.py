from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) abortMultipartUpload(')
b=s.index('// listMultipartUploadsPage',a)
q=s[a:b]
old=q
q=q.replace('if _, err := s.lookupUploadLocked(bucket, key, uploadID); err != nil {','up, err := s.lookupUploadLocked(bucket, key, uploadID)\n\tif err != nil {')
q=q.replace('\tdelete(s.uploads, uploadID)','''	// The abort is durable. The optional prefix worker may finish an
	// in-flight read but no longer needs to start another one.
	if up.prefix != nil {
		up.prefix.aborted.Store(true)
	}
	delete(s.uploads, uploadID)''')
assert q!=old
s=s[:a]+q+s[b:]
needle='type mpPrefix struct {\n'
assert s.count(needle)==1
s=s.replace(needle,needle+'\taborted atomic.Bool // written only after a successful abort frame\n')
a=s.index('func (s *Store) runPrefix(')
b=s.index('// holdPrefix',a)
q=s[a:b]
old='if err != nil || s.prefixClosed.Load() {'
assert q.count(old)==1
q=q.replace(old,'if err != nil || s.prefixClosed.Load() || pf.aborted.Load() {')
s=s[:a]+q+s[b:]
p.write_text(s)
