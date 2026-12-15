from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (s *Store) deleteBucket(');j=s.index('\n// DeleteObject',i)
v=s[i:j]
p='''	for _, up := range s.uploads {
		if up.bucket == name {
			return errBucketNotEmpty
		}
	}
'''
assert v.count(p)==1 and 's.commitMu.Lock()' in v and 'defer s.mu.Unlock()' in v
w='''	detached := ma3518Detach.Load() && len(s.uploads)>=16384
	if detached {s.mu.Unlock()}
	if ma3518BucketScanHook!=nil {ma3518BucketScanHook()}
	hasUpload:=false
	for _, up := range s.uploads {
		if up.bucket == name {
			hasUpload=true
			break
		}
	}
	if detached {s.mu.Lock()}
	if hasUpload {return errBucketNotEmpty}
'''
h='''var ma3518Detach atomic.Bool
var ma3518BucketScanHook func()

'''
b.write_text(s[:i]+h+v.replace(p,w)+s[j:])
