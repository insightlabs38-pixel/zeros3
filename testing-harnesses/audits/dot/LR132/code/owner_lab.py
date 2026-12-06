from pathlib import Path
p=Path("work/zeros3.go");s=p.read_text()
a=s.index("func (r *remoteStore) acquire(key ");b=s.index("// settle publishes",a)
f=s[a:b].replace('''	pages := make([]*remotePage, 0, last-first+1)
	var owned []int64
	r.mu.Lock()
	defer r.mu.Unlock()''','''	r.mu.Lock()
	defer r.mu.Unlock()
	return r.lr132AcquireLocked(key,first,last)
}

func (r *remoteStore) lr132AcquireLocked(key string,first,last int64)([]*remotePage,[]int64) {
	pages := make([]*remotePage, 0, last-first+1)
	var owned []int64''',1)
assert f!=s[a:b];p.write_text(s[:a]+f+s[b:])
