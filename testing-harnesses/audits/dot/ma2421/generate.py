from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('\tfor _, up := range s.snapshotUploads() {',s.index('func (s *Store) computeStats('))
b=s.index('\tres.VersionCount',a)
assert 'res.ActiveMultipartUploadCount++' in s[a:b]
s=s[:a]+'''	res.ActiveMultipartUploadCount, res.ActiveMultipartLogicalBytes = s.statsMultipartTotals(sel)
'''+s[b:]
a=s.index('// statsScope selects')
helper='''// statsMultipartTotals takes one lock-consistent view of scoped multipart
// counts, but avoids materializing detached upload headers and small maps.
func (s *Store) statsMultipartTotals(sel statsScope) (n, bytes int64) {
	s.mu.Lock()
	n, bytes, deferred := s.statsMultipartTotalsLocked(sel)
	s.mu.Unlock()
	for _, parts := range deferred {
		for _, part := range parts {
			bytes += part.size
		}
	}
	return n, bytes
}

// Held: Store.mu. Wide selected maps use the existing clone-and-unlock
// policy rather than moving full wide-map walks into the writer critical
// section. Unselected maps are never copied.
func (s *Store) statsMultipartTotalsLocked(sel statsScope) (n, bytes int64, deferred []map[int]*multipartPart) {
	for _, up := range s.uploads {
		if !sel.matches(up.bucket, up.key) { continue }
		n++
		if len(up.parts)>64 {
			deferred=append(deferred,maps.Clone(up.parts))
			continue
		}
		for _, part := range up.parts { bytes += part.size }
	}
	return
}

'''
p.write_text(s[:a]+helper+s[a:])
