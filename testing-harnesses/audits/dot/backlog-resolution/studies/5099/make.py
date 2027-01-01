from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old='recLocks  map[string]chan struct{} // per record collection: one batch, fork or deletion at a time (section 16zz4)'
assert s.count(old)==1
s=s.replace(old,'recLocksMu sync.Mutex // only live and recently idle collection locks\n\trecLocks map[string]*recLockSlot\n\trecIdleHead,recIdleTail *recLockSlot\n\trecIdleCount int',1)
a=s.index('// recLockFor is recLock, unless ctx ends before.')
z=s.index('// RecordsCreate publishes',a)
s=s[:a]+'''// recLockSlot has one reference for each active holder or waiter. Slots
// with no references are a bounded idle LRU, not historical collection entries.
// No slot is reassigned to a different collection.
type recLockSlot struct {
	ch chan struct{}
	id string
	refs int
	prev,next *recLockSlot
}
const recLockIdleMax=1024

func(st *volState) recIdleRemove(m *recLockSlot){
	if m.prev!=nil{m.prev.next=m.next}else{st.recIdleHead=m.next}
	if m.next!=nil{m.next.prev=m.prev}else{st.recIdleTail=m.prev}
	m.prev,m.next=nil,nil
	st.recIdleCount--
}
func(st *volState) recIdleAdd(m *recLockSlot){
	m.prev,m.next=st.recIdleTail,nil
	if st.recIdleTail!=nil{st.recIdleTail.next=m}else{st.recIdleHead=m}
	st.recIdleTail=m
	st.recIdleCount++
	if st.recIdleCount>recLockIdleMax{
		x:=st.recIdleHead;st.recIdleRemove(x);delete(st.recLocks,x.id)
	}
}

// recLockFor keeps stable lock identity under contention, bounded idle
// cache retention and observable cancellation before starting work.
func(s *Store) recLockFor(ctx context.Context,id string)(func(),error){
	if err:=ctx.Err();err!=nil{return nil,err}
	st:=&s.vols
	st.recLocksMu.Lock()
	if st.recLocks==nil{st.recLocks=map[string]*recLockSlot{}}
	m:=st.recLocks[id]
	if m==nil{m=&recLockSlot{ch:make(chan struct{},1),id:id};st.recLocks[id]=m}else if m.refs==0{st.recIdleRemove(m)}
	m.refs++
	st.recLocksMu.Unlock()
	drop:=func(){
		st.recLocksMu.Lock()
		m.refs--
		if m.refs==0{st.recIdleAdd(m)}
		st.recLocksMu.Unlock()
	}
	select{
	case m.ch<-struct{}{}:
		if err:=ctx.Err();err!=nil{<-m.ch;drop();return nil,err}
		var released atomic.Bool
		return func(){if !released.Swap(true){<-m.ch;drop()}},nil
	case <-ctx.Done():
		drop()
		return nil,ctx.Err()
	}
}

'''+s[z:]
p.write_text(s)
