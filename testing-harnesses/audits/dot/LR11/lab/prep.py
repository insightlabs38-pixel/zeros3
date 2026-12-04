from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('type remoteStore struct {'); b=s.index('type remotePageKey struct {',a)
t=s[a:b].replace('type remoteStore struct {','''type remoteStore struct {
    lr11Mode uint8
    lr11Probation remotePage // list sentinel; under mu
    lr11Bytes int64
    lr11Promotions,lr11ProbationEvictions int64
''',1)
s=s[:a]+t+s[b:]
a=s.index('type remotePage struct {'); b=s.index('var remoteStores sync.Map',a)
t=s[a:b].replace('type remotePage struct {','''type remotePage struct {
    lr11Probation,lr11Demand bool
''',1)
s=s[:a]+t+s[b:]
s=s.replace('r.lru.next, r.lru.prev = &r.lru, &r.lru\n\treturn r','r.lru.next, r.lru.prev = &r.lru, &r.lru\n r.lr11Probation.next,r.lr11Probation.prev=&r.lr11Probation,&r.lr11Probation\n return r',1)
a=s.index('func (r *remoteStore) acquire('); b=s.index('// settle publishes',a)
t=s[a:b].replace('''func (r *remoteStore) acquire(key string, first, last int64) ([]*remotePage, []int64) {
''','''func (r *remoteStore) acquire(key string,first,last int64)([]*remotePage,[]int64){
    return r.lr11Acquire(key,first,last,true)
}

func(r *remoteStore) lr11Front(p *remotePage) {
    if !p.lr11Probation{r.lruFront(p);return}
    h:=&r.lr11Probation
    p.next,p.prev=h.next,h
    h.next.prev,h.next=p,p
}

func (r *remoteStore) lr11Acquire(key string, first, last int64, demand bool) ([]*remotePage, []int64) {
''',1)
t=t.replace('''if p.prev != nil {
				r.lruUnlink(p)
				r.lruFront(p)
				r.stats.PageHits.Add(1)
			} else {
				r.stats.Waits.Add(1)
			}''','''ready:=p.prev!=nil
            if ready{r.lruUnlink(p)}
            if p.lr11Probation && demand {
                if p.lr11Demand || r.lr11Mode==1 {
                    if ready{r.lr11Bytes-=int64(len(p.data))}
                    p.lr11Probation=false
                    r.lr11Promotions++
                }
                p.lr11Demand=true
            }
            if ready{
                r.lr11Front(p)
                r.stats.PageHits.Add(1)
            }else{r.stats.Waits.Add(1)}''',1)
t=t.replace('p := &remotePage{k: k, ready: make(chan struct{})}','''p := &remotePage{k: k, ready: make(chan struct{})}
        if r.lr11Mode==2||(r.lr11Mode==1||r.lr11Mode==3)&&!demand{
            p.lr11Probation=true
            p.lr11Demand=demand
        }''',1)
s=s[:a]+t+s[b:]
a=s.index('func (r *remoteStore) settle('); b=s.index('// fill fetches',a)
t=s[a:b].replace('r.lruFront(p)\n\t\t\tr.used += int64(len(p.data))','''r.lr11Front(p)
            r.used+=int64(len(p.data))
            if p.lr11Probation{r.lr11Bytes+=int64(len(p.data))}''',1)
t=t.replace('''for r.used > remoteCacheBytes && r.lru.prev != &r.lru {''','''if r.lr11Mode!=0 {
        cap:=min(remoteCacheBytes,max(remotePageBytes,remoteCacheBytes/4)); if r.lr11Mode==3 {cap=remoteCacheBytes}
        for (r.lr11Bytes>cap||r.used>remoteCacheBytes)&&r.lr11Probation.prev!=&r.lr11Probation {
            v:=r.lr11Probation.prev
            r.lruUnlink(v)
            delete(r.pages,v.k)
            n:=int64(len(v.data))
            r.used-=n;r.lr11Bytes-=n
            r.lr11ProbationEvictions++
            r.stats.Evictions.Add(1)
        }
    }
    for r.used > remoteCacheBytes && r.lru.prev != &r.lru {''',1)
s=s[:a]+t+s[b:]
a=s.index('func (r *remoteStore) invalidate(');b=s.index('// prefetch starts',a)
t=s[a:b].replace('r.used -= int64(len(p.data))','r.used -= int64(len(p.data))\n if p.lr11Probation{r.lr11Bytes-=int64(len(p.data))}',1)
s=s[:a]+t+s[b:]
a=s.index('func (r *remoteStore) prefetch(');b=s.index('// ---- persistent page cache',a)
s=s[:a]+s[a:b].replace('pages, owned := r.acquire(key, first, last)','pages, owned := r.lr11Acquire(key, first, last,false)',1)+s[b:]
Path(sys.argv[2]).write_text(s)
