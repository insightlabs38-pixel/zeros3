from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (r *remoteStore) prefetch(')
j=s.index('if !reserveBudget(&r.ahead, bytes, remoteCacheBytes/2) {',i)
k=s.index('\n\t\t}',j)
s=s[:j]+'''if !reserveBudget(&r.ahead, bytes, remoteCacheBytes/2) {
			if r.prefetchResident(key, first, last) {
				continue
			}
			return'''+s[k:]
i=s.index('// prefetch starts fetching')
s=s[:i]+'''// prefetchResident checks a rejected run without touching LRU or accounting.
func (r *remoteStore) prefetchResident(key string, first, last int64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if last-first >= int64(len(r.pages)) {
		return false
	}
	for i := first; i <= last; i++ {
		if p := r.pages[remotePageKey{key, i}]; p == nil || p.prev == nil {
			return false
		}
	}
	return true
}

'''+s[i:]
b.write_text(s)
