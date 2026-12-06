from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index("func (r *remoteStore) acquire(key ");b=s.index("// settle publishes",a)
f=s[a:b].replace('''	pages := make([]*remotePage, 0, last-first+1)
	var owned []int64
	r.mu.Lock()
	defer r.mu.Unlock()''','''	r.mu.Lock()
	defer r.mu.Unlock()
	return r.acquireLocked(key, first, last)
}

func (r *remoteStore) acquireLocked(key string, first, last int64) ([]*remotePage, []int64) {
	pages := make([]*remotePage, 0, last-first+1)
	var owned []int64''',1);assert f!=s[a:b];s=s[:a]+f+s[b:]
a=s.index('// prefetch starts fetching')
s=s[:a]+'''// reservePrefetch acquires the missing pages that this batch will actually
// fill. Existing ready or pending pages do not consume its reservation.
// Hold the page lock across counting and acquiring so a demand or another
// prefetch cannot take ownership between those operations.
func (r *remoteStore) reservePrefetch(key string, first, last int64) ([]*remotePage, []int64, int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	left := remoteCacheBytes/2 - r.ahead.Load()
	var need int64
	for i := first; i <= last; i++ {
		if r.pages[remotePageKey{key, i}] == nil {
			need += remotePageBytes
			if need > left {
				return nil, nil, 0
			}
		}
	}
	if need==0 {
		return nil,nil,0
	}
	r.ahead.Add(need)
	pages,owned:=r.acquireLocked(key,first,last)
	return pages,owned,need
}

'''+s[a:]
a=s.index('func (r *remoteStore) prefetch(');b=s.index('// ---- persistent page cache',a)
f=s[a:b].replace('''		bytes := (last - first + 1) * remotePageBytes
		if r.ahead.Add(bytes) > remoteCacheBytes/2 {
			r.ahead.Add(-bytes)
			return
		}
		pages, owned := r.acquire(key, first, last)''','''		pages, owned, bytes := r.reservePrefetch(key, first, last)
		if bytes == 0 {
			continue // an unaffordable range does not suppress smaller ranges
		}''',1)
f=f.replace('''			if len(owned) > 0 {
				r.fill(key, size, pages, owned, first)
			}''','''			r.fill(key, size, pages, owned, first)''',1)
assert f!=s[a:b];s=s[:a]+f+s[b:];p.write_text(s)
