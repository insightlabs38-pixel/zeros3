from pathlib import Path
import hashlib,sys
b=Path(sys.argv[1]).read_bytes()
assert hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()=="5b26f4bbe9120694084db55cb7cb761681b8af66"
s=b.decode()
def once(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
start=s.index("func (s *Store) nsObjectView(")
end=s.index("\nfunc (s *Store) nsHistoryView",start)
old=s[start:end]
assert "return newNSView(ns.obj, lo, nsObjDead, dec, layers...), release, nil" in old
s=s[:start]+"""type ma3069ObjectCapture struct {
    table *nsTable
    layers [2][][]nsKV[*objectEntry]
    n int
    gen *nsGen
}

func (s *Store) ma3069Capture() (ma3069ObjectCapture,error) {
    ns:=&s.ns
    if ns.damaged!=nil { return ma3069ObjectCapture{},ns.damaged }
    c:=ma3069ObjectCapture{table:ns.obj,n:1,gen:ns.gen}
    c.layers[0]=ns.objMut.snapshot()
    if ns.objFrozen!=nil {c.layers[1]=ns.objFrozen.blocks;c.n=2}
    if c.gen!=nil { c.gen.acquire() }
    return c,nil
}

func (c *ma3069ObjectCapture) view(lo string) (*nsView[*objectEntry],func()) {
    release:=func(){}
    var decode func([]byte)(*objectEntry,error)
    if c.gen!=nil {g:=c.gen; release,decode=g.release,g.decodeObject}
    return newNSView(c.table,lo,nsObjDead,decode,c.layers[:c.n]...),release
}

// The following mode and instrumentation are confined to this benchmark.
type ma3069ViewHook struct { arrived,unblock chan struct{} }
var ma3069Hook atomic.Pointer[ma3069ViewHook]
var ma3069Mode atomic.Uint32
var ma3069Measured atomic.Bool
var ma3069HeldNanos atomic.Int64
func ma3069BeforeSeek() {
    if hook:=ma3069Hook.Swap(nil);hook!=nil {close(hook.arrived); <-hook.unblock}
}
"""+old+s[end:]
start=s.index("func (s *Store) ListObjectsV2(")
end=s.index("\n// ====",start)
o=s[start:end]
a="""s.mu.Lock()
	if _, ok := s.buckets[bucket]; !ok {
		s.mu.Unlock()
		return page, errNoSuchBucket
	}
	view, release, err := s.nsObjectView(from)
	s.mu.Unlock()
	if err != nil {
		return page, err
	}
	defer release()"""
b="""mode:=ma3069Mode.Load()
    measured:=ma3069Measured.Load()
    s.mu.Lock()
    var startHold time.Time
    if measured {startHold=time.Now()}
    unlock:=func() {
        if measured {ma3069HeldNanos.Add(time.Since(startHold).Nanoseconds())}
        s.mu.Unlock()
    }
    if _,ok:=s.buckets[bucket];!ok {unlock();return page,errNoSuchBucket}
    var view *nsView[*objectEntry]
    var release func()
    var err error
    if mode==1 {
        var capture ma3069ObjectCapture
        capture,err=s.ma3069Capture()
        unlock()
        if err==nil {
            ma3069BeforeSeek()
            view,release=capture.view(from)
        }
    } else {
        ma3069BeforeSeek()
        view,release,err=s.nsObjectView(from)
        unlock()
    }
    if err!=nil {return page,err}
    defer release()"""
assert o.count(a)==1
s=s[:start]+o.replace(a,b)+s[end:]
Path(sys.argv[2]).write_text(s)
