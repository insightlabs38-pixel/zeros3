from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func (r *remoteStore) acquire(key')
b=s.index('// remoteSeedKey',a)
x=s[a:b]
first=x.index('\tpages := make(')
last=x.index('\tr.mu.Lock()',first)
assert 'var owned []int64' in x[first:last]
x=x[:first]+'''	return r.acquireInto(key, first, last, nil, nil)
}

// acquireInto may use caller-owned scratch. It never keeps either slice.
func (r *remoteStore) acquireInto(key string, first, last int64, pages []*remotePage, owned []int64) ([]*remotePage, []int64) {
	if count := last-first+1; count > int64(cap(pages)) {
		pages = make([]*remotePage, 0, count)
	}
'''+x[last:]
s=s[:a]+x+s[b:]
a=s.index('func (r *remoteStore) readAtCtx(')
b=s.index('// invalidate drops',a)
t=s[a:b]
q='\tpages, owned := r.acquire(key, first, last)'
assert t.count(q)==1
t=t.replace(q,'''	var pages []*remotePage
	var owned []int64
	if last-first < 4 {
		var pageScratch [4]*remotePage
		var ownedScratch [4]int64
		pages, owned = r.acquireInto(key, first, last, pageScratch[:0], ownedScratch[:0])
	} else {
		pages, owned = r.acquire(key, first, last)
	}''')
p.write_text(s[:a]+t+s[b:])
