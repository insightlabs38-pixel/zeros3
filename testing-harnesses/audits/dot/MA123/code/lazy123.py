from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("type packWindows struct {")
b=s.index("// readAt reads n bytes at off",a)
q=s[a:b]
q=q.replace('loading  []*packWinFlight','pending  packWinPending\n\tmore     []packWinPending')
assert 'pending  packWinPending' in q
i=q.index('type packWinFlight struct {')
j=q.index('// get returns',i)
q=q[:i]+'''type packWinFlight struct {
	start int64
	done  chan struct{}
	data  []byte
}

// A solitary read reserves only the inline geometry. Create a channel and
// result carrier only when a second reader actually joins.
type packWinPending struct {
	path string
	start, end int64
	active bool
	wait *packWinFlight
}

func (p *packWinPending) join(path string, off, need, width int64) *packWinFlight {
	if !p.active || p.path != path || p.start > off || p.end < need || p.end-p.start > 2*width {
		return nil
	}
	if p.wait == nil {
		p.wait = &packWinFlight{start:p.start,done:make(chan struct{})}
	}
	return p.wait
}

func (w *packWindows) awaitWindow(path string, off, need, start, end int64) (*packWinFlight, int) {
	if f:=w.pending.join(path,off,need,end-start); f!=nil { return f, 0 }
	free := -1
	for i:=range w.more {
		p:=&w.more[i]
		if f:=p.join(path,off,need,end-start); f!=nil { return f, 0 }
		if !p.active && free<0 {free=i}
	}
	p:=packWinPending{path:path,start:start,end:end,active:true}
	if !w.pending.active {
		w.pending=p
		return nil,1
	}
	if free>=0 {
		w.more[free]=p
		return nil,free+2
	}
	if len(w.more)+1 >= packWindowsMax {return nil,0}
	w.more=append(w.more,p)
	return nil,len(w.more)+1
}

func (w *packWindows) windowDone(slot int,buf []byte) {
	if slot==0 {return}
	p:=&w.pending
	if slot>1 {p=&w.more[slot-2]}
	f:=p.wait
	*p=packWinPending{}
	if f!=nil {
		f.data=buf
		close(f.done)
	}
}

'''+q[j:]
Path(sys.argv[2]).write_text(s[:a]+q+s[b:])
