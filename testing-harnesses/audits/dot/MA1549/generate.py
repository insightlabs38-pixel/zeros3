from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func (r *remoteStore) acquire(key')
b=s.index('// remoteSeedKey',a)
x=s[a:b]
first=x.index('\tpages := make(')
last=x.index('\tr.mu.Lock()',first)
helper=x[first:last]
assert 'var owned []int64' in helper
x=x[:first]+'''	return r.acquireInto(key, first, last, nil, nil)
}

func (r *remoteStore) acquireInto(key string, first, last int64, pages []*remotePage, owned []int64) ([]*remotePage, []int64) {
	if count := last-first+1; count > int64(cap(pages)) {
		pages = make([]*remotePage, 0, count)
	}
'''+x[last:]
s=s[:a]+'var ma1549Scratch bool\n\n'+x+s[b:]
a=s.index('func (r *remoteStore) readAtCtx(')
b=s.index('// invalidate drops',a)
t=s[a:b]
q='\tpages, owned := r.acquire(key, first, last)'
assert t.count(q)==1
t=t.replace(q,'''	var pages []*remotePage
	var owned []int64
	if ma1549Scratch {
		var ps [4]*remotePage
		var os [4]int64
		pages, owned = r.acquireInto(key, first, last, ps[:0], os[:0])
	} else {
		pages, owned = r.acquire(key, first, last)
	}''')
p.write_text(s[:a]+t+s[b:])
