from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) ListObjectsV2(');b=s.index('// 8. AWS SigV4',a)
q=s[a:b]
q=q.replace('if _, ok := s.buckets[bucket]; !ok {','be, ok := s.buckets[bucket]\n\tif !ok {')
q=q.replace('view, release, err := s.nsObjectView(from)','''// Only a plain first page can price the candidate count without a scan.
	n := 0
	if prefix == "" && delimiter == "" && startAfterKey == "" {
		n = min(1000,maxKeys,be.count)
	}
	view, release, err := s.nsObjectView(from)''')
q=q.replace('var lastGroup, last []byte','''if n > 0 {
		page.contents = make([]listedObject,0,n)
	}

	var lastGroup, last []byte''')
assert q.count('n = min(1000,maxKeys,be.count)')==1
p.write_text(s[:a]+q+s[b:])
