from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();a='recLocks  map[string]chan struct{} // per record collection: one batch, fork or deletion at a time (section 16zz4)';assert s.count(a)==1;s=s.replace(a,'''recLocksMu sync.Mutex
 recLocks map[string]*recLockSlot
 recLockSize atomic.Int64
 recLockPeak int''')
a=s.index('// recLockFor is recLock, unless ctx ends before.');b=s.index('// RecordsCreate publishes',a)
s=s[:a]+'''// A slot has one reference for every holder or waiter. Acquisition increases
// the reference under the registry lock; retirement is allowed only after all
// references are gone. Slots are never reassigned to another identity.
type recLockSlot struct { id string; ch chan struct{}; refs atomic.Int64 }
const recLockIdleMax=1024

// recLockTrimLocked releases excess historical registry storage after an
// active burst. Rehashing changes only registry pointers, not lock identities.
func (st *volState) recLockTrimLocked(){
    n:=len(st.recLocks)
    if st.recLockPeak>2*recLockIdleMax && n<st.recLockPeak/4 {
        q:=make(map[string]*recLockSlot,n);for id,m:=range st.recLocks{q[id]=m};st.recLocks=q;st.recLockPeak=n
    }
    st.recLockSize.Store(int64(n))
}

// Fast release does not mutate the registry at all while its total number of
// entries is within the idle cache budget. Above budget, an idle slot removes
// itself if still current, even if no subsequent acquisition ever occurs.
func (st *volState) recLockDrop(m *recLockSlot){
    if m.refs.Add(-1)!=0||st.recLockSize.Load()<=recLockIdleMax{return}
    st.recLocksMu.Lock()
    if len(st.recLocks)>recLockIdleMax&&m.refs.Load()==0&&st.recLocks[m.id]==m{
        delete(st.recLocks,m.id);st.recLockTrimLocked()
    }
    st.recLocksMu.Unlock()
}

func (s *Store) recLockFor(ctx context.Context,id string)(func(),error){
    if e:=ctx.Err();e!=nil{return nil,e}
    st:=&s.vols;st.recLocksMu.Lock()
    if st.recLocks==nil{st.recLocks=map[string]*recLockSlot{}}
    m:=st.recLocks[id]
    if m==nil{
        if len(st.recLocks)>=recLockIdleMax{
            // A bounded opportunistic search avoids scanning a huge entirely
            // active registry on every new ID. Releases finish reclamation.
            scanned:=0
            for k,x:=range st.recLocks{if x.refs.Load()==0{delete(st.recLocks,k);break};scanned++;if scanned==64{break}}
        }
        m=&recLockSlot{id:id,ch:make(chan struct{},1)};st.recLocks[id]=m
        st.recLockPeak=max(st.recLockPeak,len(st.recLocks));st.recLockSize.Store(int64(len(st.recLocks)))
    }
    m.refs.Add(1);st.recLocksMu.Unlock()
    select {
    case m.ch<-struct{}{}:
        if e:=ctx.Err();e!=nil{<-m.ch;st.recLockDrop(m);return nil,e}
        var released atomic.Bool
        return func(){if !released.Swap(true){<-m.ch;st.recLockDrop(m)}},nil
    case <-ctx.Done():st.recLockDrop(m);return nil,ctx.Err()
    }
}

'''+s[b:];Path(sys.argv[2]).write_text(s)
