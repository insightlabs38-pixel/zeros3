from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
o='func (s *Store) manifestCreatedAt(obj *objectEntry, h *packHandles) (time.Time, error) {'
assert s.count(o)==1
n='''var ma1678Flight bool
var ma1678Active atomic.Int32
var ma1678Mu sync.Mutex
type ma1678Key struct {store *Store; sum [32]byte; id string}
type ma1678State struct { done chan struct{}; t time.Time; err error}
var ma1678Pending=map[ma1678Key]*ma1678State{}

'''+o+'''
	if !ma1678Flight || ma1678Active.Load()<2 {
		return s.manifestCreatedAtOne(obj,h)
	}
	k:=ma1678Key{s,obj.manifestSHA256,obj.manifestUUID}
	ma1678Mu.Lock()
	if f:=ma1678Pending[k]; f!=nil {
		ma1678Mu.Unlock()
		<-f.done
		return f.t,f.err
	}
	f:=&ma1678State{done:make(chan struct{})}
	ma1678Pending[k]=f
	ma1678Mu.Unlock()
	f.t,f.err=s.manifestCreatedAtOne(obj,h)
	ma1678Mu.Lock()
	delete(ma1678Pending,k)
	close(f.done)
	ma1678Mu.Unlock()
	return f.t,f.err
}
func (s *Store) manifestCreatedAtOne(obj *objectEntry,h *packHandles)(time.Time,error){'''
s=s.replace(o,n)
a=s.index('func (srv *Server) handleListObjectsV2');b=s.index('// xmlAppendListKey',a)
q=s[a:b]
o='h := &packHandles{fds: &srv.store.fds}'
assert q.count(o)==1
s=s[:a]+q.replace(o,'''if ma1678Flight && len(page.contents)>=128{
		ma1678Active.Add(1)
		defer ma1678Active.Add(-1)
	}
	'''+o)+s[b:]
p.write_text(s)
