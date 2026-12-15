from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (s *Store) ListBuckets() []bucketEntry')
j=s.index('\n// HeadBucket',i)
v=s[i:j]
assert v.count('defer s.mu.Unlock()')==1 and v.count('sort.Slice(out,')==1
scope='''var ma3484SortBuckets atomic.Int32
var ma3484BucketLockNS atomic.Int64

func (s *Store) ListBuckets() []bucketEntry {
	s.mu.Lock()
	locked:=time.Now()
	mode:=ma3484SortBuckets.Load()
	out := make([]bucketEntry, 0, len(s.buckets))
	for _, b := range s.buckets {
		out = append(out, bucketEntry{name: b.name, createdAt: b.createdAt})
	}
	if mode!=0 {
		ma3484BucketLockNS.Add(time.Since(locked).Nanoseconds())
		s.mu.Unlock()
	}
	if mode==2 {
		slices.SortFunc(out,func(a,b bucketEntry)int {return strings.Compare(a.name,b.name)})
	} else {
		sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	}
	if mode==0 {
		ma3484BucketLockNS.Add(time.Since(locked).Nanoseconds())
		s.mu.Unlock()
	}
	return out
}
'''
b.write_text(s[:i]+scope+s[j:])
