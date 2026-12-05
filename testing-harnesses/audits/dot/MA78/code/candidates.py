#!/usr/bin/env python3
"""Create the source-preserving MA78 alternatives from pinned DF40."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def rep(a,b):
 global s
 if s.count(a)!=1:raise RuntimeError((s.count(a),a))
 s=s.replace(a,b,1)

def flight():
 rep("""// session is one decode context: resolver, bounded window cache, opened dependencies.""","""// A flight joins identical cold operations only while one is in progress.
// It does not cache errors. A waiter owns its own cancellation, and a
// canceled leader is not evidence about a live waiter's requested value.
type ncNumcore_call[V any] struct {
	done chan struct{}
	value V
	err error
}
type ncNumcore_flight[K comparable,V any] struct {
	mu sync.Mutex
	pending map[K]*ncNumcore_call[V]
}
func (g *ncNumcore_flight[K,V]) run(ctx context.Context,key K,load func()(V,error))(V,error) {
	var zero V
	for {
		if err:=ctx.Err();err!=nil {return zero,err}
		g.mu.Lock()
		if old:=g.pending[key];old!=nil {
			g.mu.Unlock()
			select {
			case <-ctx.Done(): return zero,ctx.Err()
			case <-old.done:
				if errors.Is(old.err,context.Canceled)||errors.Is(old.err,context.DeadlineExceeded) {continue}
				return old.value,old.err
			}
		}
		c:=&ncNumcore_call[V]{done:make(chan struct{})}
		if g.pending==nil {g.pending=map[K]*ncNumcore_call[V]{}}
		g.pending[key]=c
		g.mu.Unlock()
		c.value,c.err=load()
		g.mu.Lock()
		delete(g.pending,key)
		close(c.done)
		g.mu.Unlock()
		return c.value,c.err
	}
}

// session is one decode context: resolver, bounded window cache, opened dependencies.""")

def window():
 rep("""func (c *ncNumcoreWinCache) put(k ncNumcore_winKey, data []byte) {""","""// ready rechecks after joining the scheduling path, without another lookup miss.
func (c *ncNumcoreWinCache) ready(k ncNumcore_winKey) []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e:=c.m[k];e!=nil {
		c.ll.MoveToFront(e)
		return e.Value.(*ncNumcore_winEnt).data
	}
	return nil
}

type ncNumcore_winFlight struct {
	key ncNumcore_winKey
	depth int
}

func (c *ncNumcoreWinCache) put(k ncNumcore_winKey, data []byte) {""")
 rep("""	cache *ncNumcoreWinCache
	mu    sync.Mutex
	open  map[ncNumcoreID]ncNumcoreStored""","""	cache *ncNumcoreWinCache
	winWork ncNumcore_flight[ncNumcore_winFlight,[]byte]
	mu    sync.Mutex
	open  map[ncNumcoreID]ncNumcoreStored""")
 rep("""	t := &o.T[ti]
	_, n := t.winBytes(k)
	out := make([]byte, n)
	if err := s.decodeWindow(ctx, o, depth, ti, k, out); err != nil {
		return nil, err
	}
	s.cache.put(key, out)
	return out, nil""","""	// An active decode depends only on deeper levels. Preserve that
	// ordering for waiters as well, including when a dependency is refused.
	return s.winWork.run(ctx,ncNumcore_winFlight{key,depth},func()([]byte,error){
		if b:=s.cache.ready(key); b!=nil {return b,nil}
		t := &o.T[ti]
		_, n := t.winBytes(k)
		out := make([]byte, n)
		if err := s.decodeWindow(ctx, o, depth, ti, k, out); err != nil {
			return nil, err
		}
		s.cache.put(key, out)
		return out, nil
	})""")
def opened():
 rep("""	open  map[ncNumcoreID]ncNumcoreStored
	aux   map[ncNumcoreID]*ncQcoreIMatrix""","""	open  map[ncNumcoreID]ncNumcoreStored
	openWork ncNumcore_flight[ncNumcoreID,ncNumcoreStored]
	aux   map[ncNumcoreID]*ncQcoreIMatrix""")
 rep("""	if s.rv == nil {
		return ncNumcoreStored{}, ncNumcoreErrMissing7
	}
	st, err := s.rv.Open(ctx, id)
	if err != nil {
		return ncNumcoreStored{}, err
	}
	if st.Obj == nil {
		if st.Raw == nil || st.Lay.Validate() != nil {
			return ncNumcoreStored{}, ncNumcoreErrMissing7
		}
	} else if st.Obj.FileSHA != id {
		return ncNumcoreStored{}, ncNumcoreErrMissing7
	}
	s.mu.Lock()
	s.open[id] = st
	s.mu.Unlock()
	return st, nil""","""	if s.rv == nil {
		return ncNumcoreStored{}, ncNumcoreErrMissing7
	}
	return s.openWork.run(ctx,id,func()(ncNumcoreStored,error){
		s.mu.Lock()
		st,ok:=s.open[id]
		s.mu.Unlock()
		if ok {return st,nil}
		st, err := s.rv.Open(ctx, id)
		if err != nil {
			return ncNumcoreStored{}, err
		}
		if st.Obj == nil {
			if st.Raw == nil || st.Lay.Validate() != nil {
				return ncNumcoreStored{}, ncNumcoreErrMissing7
			}
		} else if st.Obj.FileSHA != id {
			return ncNumcoreStored{}, ncNumcoreErrMissing7
		}
		s.mu.Lock()
		s.open[id] = st
		s.mu.Unlock()
		return st, nil
	})""")

def aux():
 rep("""	aux   map[ncNumcoreID]*ncQcoreIMatrix
	gaps  map[ncNumcoreID][]byte""","""	aux   map[ncNumcoreID]*ncQcoreIMatrix
	auxWork ncNumcore_flight[ncNumcoreID,*ncQcoreIMatrix]
	gaps  map[ncNumcoreID][]byte""")
 rep("""		b, err := s.rv.Aux(ctx, id)
		if err != nil {
			return nil, err
		}
		if ncNumcoreID(sha256.Sum256(b)) != id {
			return nil, ncNumcoreErrMissing7
		}
		if im, err = ncQcoreParseIMatrix(b); err != nil {
			return nil, ncNumcoreErrMissing7
		}
		s.mu.Lock()
		s.aux[id] = im
		s.mu.Unlock()""","""		var err error
		im,err=s.auxWork.run(ctx,id,func()(*ncQcoreIMatrix,error){
			s.mu.Lock()
			im,ok:=s.aux[id]
			s.mu.Unlock()
			if ok {return im,nil}
			b, err := s.rv.Aux(ctx, id)
			if err != nil {
				return nil, err
			}
			if ncNumcoreID(sha256.Sum256(b)) != id {
				return nil, ncNumcoreErrMissing7
			}
			if im, err = ncQcoreParseIMatrix(b); err != nil {
				return nil, ncNumcoreErrMissing7
			}
			s.mu.Lock()
			s.aux[id] = im
			s.mu.Unlock()
			return im,nil
		})
		if err!=nil{return nil,err}""")

def perm():
 rep("""	rows := size / w / cols
	rb := cols * w
	for r := int64(0); r < int64(n)/cols; r++ {
		sr := ref.Perm.srcRow(lo/cols+r, rows)
		if err := src.ReadTensor(ctx, int(ref.TIdx), sr*rb, buf[r*rb:(r+1)*rb]); err != nil {
			return ncNumcoreBase{}, err
		}
	}
	return ncNumcoreBase{DT: dt, Data: buf}, nil""","""	rows := size / w / cols
	rb := cols * w
	heads:=int64(ref.Perm.Heads)
	first,total:=lo/cols,int64(n)/cols
	// The native permutation leaves identity/indivisible layouts unchanged.
	if ref.Perm.Kind!=1||heads==0||rows%(2*heads)!=0 {
		if total!=0 {
			if err:=src.ReadTensor(ctx,int(ref.TIdx),lo*w,buf);err!=nil {return ncNumcoreBase{},err}
		}
		return ncNumcoreBase{DT:dt,Data:buf},nil
	}
	half:=rows/(2*heads)
	var scratch []byte
	// Within each head, even and odd output rows each use a contiguous
	// run in their source half. Read the two runs and scatter exactly.
	for begin:=first;begin<first+total;{
		h:=begin/(2*half)
		end:=min(first+total,(h+1)*2*half)
		for lane:=int64(0);lane<2;lane++ {
			p:=begin
			if p&1!=lane {p++}
			if p>=end {continue}
			m:=(end-p+1)/2
			srcRow:=h*2*half+lane*half+(p-h*2*half)/2
			span:=m*rb
			if m==1 {
				dst:=(p-first)*rb
				if err:=src.ReadTensor(ctx,int(ref.TIdx),srcRow*rb,buf[dst:dst+rb]);err!=nil {return ncNumcoreBase{},err}
				continue
			}
			if int64(cap(scratch))<span {scratch=make([]byte,span)}
			run:=scratch[:span]
			if err:=src.ReadTensor(ctx,int(ref.TIdx),srcRow*rb,run);err!=nil {return ncNumcoreBase{},err}
			for i:=int64(0);i<m;i++ {
				dst:=(p+2*i-first)*rb
				copy(buf[dst:dst+rb],run[i*rb:(i+1)*rb])
			}
		}
		begin=end
	}
	return ncNumcoreBase{DT: dt, Data: buf}, nil""")

def warm():
 rep("""	s := ncNumcore_newSession(rv, opt.CacheBytes)
	if off < 0 || n < 0 || n > o.FileLen-off {""","""	s := ncNumcore_newSession(rv, opt.CacheBytes)
	return o.readRangeSession(ctx,off,n,opt,s)
}

func (o *ncNumcoreObject) readRangeSession(ctx context.Context,off,n int64,opt ncNumcoreDecOpts,s *ncNumcore_session)([]byte,ncNumcoreDecStats,error) {
	if off < 0 || n < 0 || n > o.FileLen-off {""")
 rep("""	directRange bool
}

func (c *authCtx) newZN7(""","""	directRange bool
	rangeCache *ncNumcoreWinCache
}

func (c *authCtx) newZN7(""")
 rep("""		data, _, err := b.obj.ReadRange(context.Background(), off, n, b.res, b.opt)
		if err != nil {""","""		// This cache belongs only to the authenticated body's lifetime.
		// Keep fresh gap/resolver state per read, and cap retained decoded bytes.
		if b.rangeCache==nil {
			b.rangeCache=ncNumcoreNewWinCache(4<<20)
		}
		s:=ncNumcore_newSession(b.res,b.opt.CacheBytes)
		s.cache=b.rangeCache
		data, _, err := b.obj.readRangeSession(context.Background(),off,n,b.opt,s)
		if err != nil {""")

def baseonly():
 rep("""	// An active decode depends only on deeper levels. Preserve that
	// ordering for waiters as well, including when a dependency is refused.
	return s.winWork.run(ctx,ncNumcore_winFlight{key,depth},func()([]byte,error){""","""	load:=func()([]byte,error){""")
 rep("""		s.cache.put(key, out)
		return out, nil
	})
}""","""		s.cache.put(key, out)
		return out, nil
	}
	// Top-level jobs of one session have disjoint windows. The regular
	// callers span multiple top windows but fan in only on their bases.
	if depth==0 {return load()}
	return s.winWork.run(ctx,ncNumcore_winFlight{key,depth},load)
}""")

def permrotate():
 rep("""	half:=rows/(2*heads)
	var scratch []byte
	// Within each head, even and odd output rows each use a contiguous
	// run in their source half. Read the two runs and scatter exactly.
	for begin:=first;begin<first+total;{
		h:=begin/(2*half)
		end:=min(first+total,(h+1)*2*half)
		for lane:=int64(0);lane<2;lane++ {
			p:=begin
			if p&1!=lane {p++}
			if p>=end {continue}
			m:=(end-p+1)/2
			srcRow:=h*2*half+lane*half+(p-h*2*half)/2
			span:=m*rb
			if m==1 {
				dst:=(p-first)*rb
				if err:=src.ReadTensor(ctx,int(ref.TIdx),srcRow*rb,buf[dst:dst+rb]);err!=nil {return ncNumcoreBase{},err}
				continue
			}
			if int64(cap(scratch))<span {scratch=make([]byte,span)}
			run:=scratch[:span]
			if err:=src.ReadTensor(ctx,int(ref.TIdx),srcRow*rb,run);err!=nil {return ncNumcoreBase{},err}
			for i:=int64(0);i<m;i++ {
				dst:=(p+2*i-first)*rb
				copy(buf[dst:dst+rb],run[i*rb:(i+1)*rb])
			}
		}
		begin=end
	}""","""	half:=rows/(2*heads)
	var scratch []byte
	var visited []bool
	for begin:=first;begin<first+total;{
		h:=begin/(2*half)
		end:=min(first+total,(h+1)*2*half)
		cnt:=end-begin
		stream:=buf[(begin-first)*rb:(end-first)*rb]
		firstCount:=(cnt+1)/2
		// Place each contiguous parity run in its own output section.
		for q:=int64(0);q<min(cnt,2);q++ {
			p:=begin+q
			lane:=p&1
			sr:=h*2*half+lane*half+(p-h*2*half)/2
			a,b:=int64(0),firstCount
			if q!=0 {a,b=firstCount,cnt}
			if err:=src.ReadTensor(ctx,int(ref.TIdx),sr*rb,stream[a*rb:b*rb]);err!=nil {return ncNumcoreBase{},err}
		}
		if cnt>2 {
			if scratch==nil {scratch=make([]byte,rb)}
			if int64(cap(visited))<cnt {visited=make([]bool,cnt)} else {visited=visited[:cnt];clear(visited)}
			for i:=int64(0);i<cnt;i++ {
				if visited[i] {continue}
				j:=i
				for {
					visited[j]=true
					prev:=j/2
					if j&1!=0 {prev+=firstCount}
					if prev==i {
						if j!=i {copy(stream[j*rb:j*rb+rb],scratch)}
						break
					}
					if j==i {copy(scratch,stream[i*rb:i*rb+rb])}
					copy(stream[j*rb:j*rb+rb],stream[prev*rb:prev*rb+rb])
					j=prev
				}
			}
		}
		begin=end
	}""")

def owncancel():
 rep("""	value V
	err error
}""","""	value V
	err error
	retry bool // only a leader-specific cancellation, never a shared I/O failure
}""")
 rep("""				if errors.Is(old.err,context.Canceled)||errors.Is(old.err,context.DeadlineExceeded) {continue}
				return old.value,old.err""","""				if old.retry {continue}
				return old.value,old.err""")
 rep("""		c.value,c.err=load()
		g.mu.Lock()""","""		c.value,c.err=load()
		if e:=ctx.Err();e!=nil {c.retry=errors.Is(c.err,e)}
		g.mu.Lock()""")

def dirsize():
 rep("""func (o *ncNumcoreObject) marshalDir() []byte {
	w := &ncNumcore_dw{}""","""func (o *ncNumcoreObject) marshalDir() []byte {
	w := &ncNumcore_dw{}
	// Many short windows need at least 19 descriptor bytes each. Reserve
	// once in that regime; do not change scratch behavior on small objects.
	var nwin int64
	for _,t:=range o.T {nwin+=int64(len(t.W))}
	if nwin>=64 {
		capacity:=min(int64(64<<20),nwin*21+64*int64(len(o.T))+64)
		w.b=make([]byte,0,capacity)
	}""")

def dirparams():
 rep("""func (p *ncNumcoreParams) Marshal() []byte {
	b := []byte{byte(p.Kind), byte(p.Res), byte(p.Gran), p.NB, p.Prec}""", """func (p *ncNumcoreParams) Marshal() []byte {
	return p.appendTo(nil)
}

func (p *ncNumcoreParams) marshalLen() int {
	size:=func(x uint64)int{return (bits.Len64(x|1)+6)/7}
	step:=4
	if p.Prec==2 {step=2}
	return 5+size(uint64(p.Block))+size(uint64(p.Rank))+size(uint64(len(p.Coef)))+step*len(p.Coef)
}

func (p *ncNumcoreParams) appendTo(b []byte) []byte {
	b=append(b,byte(p.Kind), byte(p.Res), byte(p.Gran), p.NB, p.Prec)""")
 rep("""			pb := t.P.Marshal()
			w.u(uint64(len(pb)))
			w.raw(pb)""","""			w.u(uint64(t.P.marshalLen()))
			w.b=t.P.appendTo(w.b)""")

for name in sys.argv[3].split(","):globals()[name]()
Path(sys.argv[2]).write_text(s)
