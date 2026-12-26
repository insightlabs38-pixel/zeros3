from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='''func (s *Store) ListBuckets() []bucketEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]bucketEntry, 0, len(s.buckets))
	for _, b := range s.buckets {
		out = append(out, bucketEntry{name: b.name, createdAt: b.createdAt})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}'''
b='''func (s *Store) ListBuckets() []bucketEntry {
	s.mu.Lock()
	out := make([]bucketEntry, 0, len(s.buckets))
	for _, b := range s.buckets {
		out = append(out, bucketEntry{name: b.name, createdAt: b.createdAt})
	}
	// The private value snapshot contains only immutable names and times.
	// Sorting need not block unrelated namespace operations.
	s.mu.Unlock()
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}'''
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,b))
