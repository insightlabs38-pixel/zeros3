from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
rep('type mpPrefix struct {\n','''var ma1642Experiment bool
var ma1642BeforeRead func()

type mpPrefix struct {
	aborted atomic.Bool // the upload's successful abort has been committed
''')
a=s.index('func (s *Store) abortMultipartUpload(')
b=s.index('// listMultipartUploadsPage',a)
old=s[a:b]
new=old.replace('if _, err := s.lookupUploadLocked(bucket, key, uploadID); err != nil {','up, err := s.lookupUploadLocked(bucket, key, uploadID)\n\tif err != nil {').replace('\tdelete(s.uploads, uploadID)','\tif ma1642Experiment && up.prefix != nil {\n\t\tup.prefix.aborted.Store(true)\n\t}\n\tdelete(s.uploads, uploadID)')
assert old!=new
s=s[:a]+new+s[b:]
a=s.index('func (s *Store) runPrefix(')
b=s.index('// holdPrefix',a)
old=s[a:b]
new=old.replace('if err != nil || s.prefixClosed.Load() {','if err != nil || s.prefixClosed.Load() || ma1642Experiment && pf.aborted.Load() {').replace('\t\t\tend := s.beginRead()','\t\t\tif ma1642BeforeRead != nil { ma1642BeforeRead() }\n\t\t\tend := s.beginRead()')
assert old!=new
s=s[:a]+new+s[b:];p.write_text(s)
