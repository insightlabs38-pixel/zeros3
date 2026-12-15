from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (s *Store) ListBuckets() []bucketEntry')
j=s.index('\n// HeadBucket',i);v=s[i:j]
d='\tdefer s.mu.Unlock()\n'
k='\tsort.Slice(out,'
assert v.count(d)==v.count(k)==1
v=v.replace(d,'').replace(k,'''	// Keep the existing small-roster behavior. At wider sizes the copied
	// scalar fields already establish the snapshot, so sorting owns no
	// Store state and need not block unrelated metadata requests.
	if len(out) >= bucketRosterDetachMin {
		s.mu.Unlock()
	} else {
		defer s.mu.Unlock()
	}
'''+k)
const='const bucketRosterDetachMin = 2048\n\n'
doc=s.rfind('\n// ListBuckets returns',0,i)+1
assert doc>0 and s[doc:i].startswith('// ListBuckets')
b.write_text(s[:doc]+const+s[doc:i]+v+s[j:])
