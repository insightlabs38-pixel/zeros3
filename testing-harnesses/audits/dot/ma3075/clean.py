from pathlib import Path
import sys,hashlib
b=Path(sys.argv[1]).read_bytes()
assert hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()=="5b26f4bbe9120694084db55cb7cb761681b8af66"
s=b.decode()
start=s.index("func (s *Store) nsObjectView(")
end=s.index("\nfunc (s *Store) nsHistoryView",start)
mid="""type nsObjectRead struct {
	table *nsTable
	layers [2][][]nsKV[*objectEntry]
	n int
	gen *nsGen
}

// nsCaptureObjects pins the namespace generation and the copy-on-write
// overlay blocks under mu. Opening its iterator does not need the lock.
func (s *Store) nsCaptureObjects() (nsObjectRead,error) {
	ns:=&s.ns
	if ns.damaged!=nil {return nsObjectRead{},ns.damaged}
	c:=nsObjectRead{table:ns.obj,n:1,gen:ns.gen}
	c.layers[0]=ns.objMut.snapshot()
	if ns.objFrozen!=nil {
		c.layers[1]=ns.objFrozen.blocks
		c.n=2
	}
	if c.gen!=nil {c.gen.acquire()}
	return c,nil
}

func (c *nsObjectRead) open(lo string) (*nsView[*objectEntry],func()) {
	release:=func(){}
	var decode func([]byte)(*objectEntry,error)
	if c.gen!=nil {
		g:=c.gen
		release,decode=g.release,g.decodeObject
	}
	return newNSView(c.table,lo,nsObjDead,decode,c.layers[:c.n]...),release
}

func (s *Store) nsObjectView(lo string) (*nsView[*objectEntry],func(),error) {
	c,err:=s.nsCaptureObjects()
	if err!=nil {return nil,nil,err}
	view,release:=c.open(lo)
	return view,release,nil
}
"""
assert "g.acquire()" in s[start:end]
s=s[:start]+mid+s[end:]
start=s.index("func (s *Store) ListObjectsV2(")
end=s.index("\n// ====",start)
old=s[start:end]
a="""view, release, err := s.nsObjectView(from)
	s.mu.Unlock()
	if err != nil {
		return page, err
	}
	defer release()"""
c="""capture, err := s.nsCaptureObjects()
	s.mu.Unlock()
	if err != nil {
		return page, err
	}
	view, release := capture.open(from)
	defer release()"""
assert old.count(a)==1
Path(sys.argv[2]).write_text(s[:start]+old.replace(a,c)+s[end:])
