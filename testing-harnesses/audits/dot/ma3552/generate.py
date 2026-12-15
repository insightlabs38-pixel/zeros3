from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (s *Store) eligibleMultipartExpiry(');j=s.index('\nfunc ',i+6)
v=s[i:j];p='s.mu.Lock()\n\tdefer s.mu.Unlock()'
q='if len(eligible) == limit {'
w='\treturn eligible\n}'
assert v.count(p)==v.count(q)==v.count(w)==1
v=v.replace(p,'''s.mu.Lock()
	// A one-row maintenance idle probe is not an expiry batch.
	prioritize := limit == maxMultipartExpiryPerPass && len(s.uploads) <= 4096''')
v=v.replace(q,'if len(eligible) == limit && !prioritize {')
v=v.replace(w,'''	s.mu.Unlock()
	if prioritize && len(eligible) > limit {
		return oldestMultipartExpiry(eligible, limit)
	}
	return eligible
}

func oldestMultipartExpiry(eligible []*multipartUpload, limit int) []*multipartUpload {
	slices.SortFunc(eligible, func(a, b *multipartUpload) int {
		if a.createdAt.Before(b.createdAt) {
			return -1
		}
		if a.createdAt.After(b.createdAt) {
			return 1
		}
		return strings.Compare(a.uploadID, b.uploadID)
	})
	// Do not pin the unchosen but potentially large part graphs for
	// the rest of the expiry pass through the slice's backing array.
	clear(eligible[limit:])
	return eligible[:limit:limit]
}
''')
b.write_text(s[:i]+v+s[j:])
