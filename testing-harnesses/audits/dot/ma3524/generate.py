from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
f='\tuploads map[string]*multipartUpload'
assert s.count(f)==1
s=s.replace(f,'\t// Live upload membership changes hold commitMu and mu. Startup replay precedes publication.\n'+f)
i=s.index('func (s *Store) deleteBucket(');j=s.index('\n// DeleteObject',i);v=s[i:j]
p='''	for _, up := range s.uploads {
		if up.bucket == name {
			return errBucketNotEmpty
		}
	}
'''
assert v.count(p)==1 and 'defer s.mu.Unlock()' in v and 'defer s.commitMu.Unlock()' in v
w='''	// Keep the small scan untouched. For a wide scan, the still-held
	// commitMu pins live upload membership and up.bucket is immutable.
	// Reacquire mu before returning or changing the visible namespace.
	detached := len(s.uploads) >= wideBucketDeleteUploadMin
	if detached {
		s.mu.Unlock()
	}
	hasUpload := false
	for _, up := range s.uploads {
		if up.bucket == name {
			hasUpload = true
			break
		}
	}
	if detached {
		s.mu.Lock()
	}
	if hasUpload {
		return errBucketNotEmpty
	}
'''
b.write_text(s[:i]+'const wideBucketDeleteUploadMin = 32 << 10\n\n'+v.replace(p,w)+s[j:])
