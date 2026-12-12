from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
a=s.index('func (s *Store) snapshotUploadsLocked()')
b=s.index('// chunkObservation',a)
stock=s[a:b]
assert stock.count('maps.Clone(up.parts)')==1
s=s[:b]+stock.replace('snapshotUploadsLocked','ma2418StockSnapshotLocked',1)+s[b:]
s=s[:a]+'''func (s *Store) snapshotUploadsLocked() []*multipartUpload {
	out := make([]*multipartUpload, len(s.uploads))
	rows := make([]multipartUpload, len(s.uploads))
	i := 0
	for _, up := range s.uploads {
		c := &rows[i]
		*c = *up
		c.parts = maps.Clone(up.parts)
		out[i] = c
		i++
	}
	return out
}

''' + s[a+len(stock):]
a=s.index('\tfor _, up := range s.snapshotUploads() {',s.index('func (s *Store) computeStats('))
b=s.index('\tres.VersionCount',a)
stock=s[a:b]
assert 'res.ActiveMultipartUploadCount++' in stock and 'res.ActiveMultipartLogicalBytes += p.size' in stock
s=s[:a]+'''	res.ActiveMultipartUploadCount, res.ActiveMultipartLogicalBytes = s.ma2418MultipartTotals(sel)
'''+s[b:]
a=s.index('func (s *Store) computeStats(')
# Preserve the doc comment immediately preceding computeStats by adding the
# side comparator before statsScope, away from that block.
a=s.index('// statsScope selects')
s=s[:a]+'''func (s *Store) ma2418MultipartTotals(sel statsScope) (n, bytes int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, up := range s.uploads {
		if !sel.matches(up.bucket, up.key) { continue }
		n++
		for _, part := range up.parts { bytes += part.size }
	}
	return
}

'''+s[a:]
p.write_text(s)
