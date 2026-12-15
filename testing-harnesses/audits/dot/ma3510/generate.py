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
assert v.count(p)==1
w='''	started := time.Now()
	visits := 0
	for _, up := range s.uploads {
		visits++
		if up.bucket == name {
			ma3510DeleteVisits.Add(int64(visits))
			ma3510ScanNS.Add(time.Since(started).Nanoseconds())
			return errBucketNotEmpty
		}
	}
	ma3510DeleteVisits.Add(int64(visits))
	ma3510ScanNS.Add(time.Since(started).Nanoseconds())
'''
b.write_text(s[:i]+'var ma3510DeleteVisits, ma3510ScanNS atomic.Int64\n\n'+v.replace(p,w)+s[j:])
