from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('\tkeep := func(t tier, batch []compactCandidate) bool {')
b=s.index('\n\tstageRemaining',a)
v=s[a:b]
x='''			_, entries, err := loadPackFile(paths[u.idx])
			if err != nil || len(entries) != len(batch) {'''
y='''			// We already loaded and checked this pack's index while
			// building the carry plan. Use it for the shape preflight.
			entries := byIdx[u.idx]
			if len(entries) != len(batch) {'''
assert v.count(x)==1
v=v.replace(x,y)
x='''if (e.codec != packCodecRaw && e.codec != packCodecDeflate) ||
					e.sha != batch[i].sum || int64(e.logical) != batch[i].size {'''
assert v.count(x)==1
v=v.replace(x,'if !repackEntryMatchesCandidate(e, batch[i]) {')
x='''			info, _, err := verifyPackFileWhile(paths[u.idx], func(e packEntry, data, stored []byte) bool {
				res.PreflightReadBytes += int64(len(data))
				encoded, codec := comp.encode(data)
				return codec == e.codec && bytes.Equal(encoded, stored)
			})
			if err == nil && info.id == u.ID {'''
y='''			n := 0
			info, _, err := verifyPackFileWhile(paths[u.idx], func(e packEntry, data, stored []byte) bool {
				res.PreflightReadBytes += int64(len(data))
				// Recheck the records of the actual opened file, not
				// just the index snapshot used by the cheap preflight.
				if n >= len(batch) || !repackEntryMatchesCandidate(e, batch[n]) {
					return false
				}
				n++
				encoded, codec := comp.encode(data)
				return codec == e.codec && bytes.Equal(encoded, stored)
			})
			if err == nil && n == len(batch) && info.id == u.ID {'''
assert v.count(x)==1
v=v.replace(x,y)
i=s.index('func (s *Store) carryLivePacksOnce(')
helper='''func repackEntryMatchesCandidate(e packEntry, c compactCandidate) bool {
	return (e.codec == packCodecRaw || e.codec == packCodecDeflate) && e.sha == c.sum && int64(e.logical) == c.size
}

'''
Path(sys.argv[2]).write_text(s[:i]+helper+s[i:a]+v+s[b:])
