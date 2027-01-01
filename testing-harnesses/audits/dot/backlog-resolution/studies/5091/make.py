from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old='recLocks  map[string]chan struct{} // per record collection: one batch, fork or deletion at a time (section 16zz4)'
assert s.count(old)==1
s=s.replace(old,'recLocksMu sync.Mutex // only the live collection-lock registry, never held while waiting\n\trecLocks map[string]*recLockSlot\n\trecLockFree sync.Pool',1)
a=s.index('// recLockFor is recLock, unless ctx ends before.')
z=s.index('// RecordsCreate publishes',a)
s=s[:a]+'''// recLockSlot has one reference for every holder or waiter in the registry.
// A slot is recycled only when none remain; its channel is then empty.
type recLockSlot struct {
	ch chan struct{}
	refs int
}

// recLockFor is recLock, unless ctx ends before. Lock identities stay stable
// through contention; the registry has no historical ID entries after the last
// holder/waiter exits. Its mutex is separate from root and pin publication.
func (s *Store) recLockFor(ctx context.Context, id string) (func(), error) {
	if err := ctx.Err(); err != nil { return nil, err }
	st := &s.vols
	st.recLocksMu.Lock()
	if st.recLocks == nil { st.recLocks = map[string]*recLockSlot{} }
	m := st.recLocks[id]
	if m == nil {
		m, _ = st.recLockFree.Get().(*recLockSlot)
		if m == nil { m = &recLockSlot{ch:make(chan struct{},1)} }
		st.recLocks[id] = m
	}
	m.refs++
	st.recLocksMu.Unlock()
	drop := func() {
		st.recLocksMu.Lock()
		m.refs--
		do := m.refs == 0
		if do { delete(st.recLocks,id) }
		st.recLocksMu.Unlock()
		if do { st.recLockFree.Put(m) }
	}
	select {
	case m.ch <- struct{}{}:
		// A ready channel and a canceled context can both win a select.
		// Do not start work if cancellation was already observable.
		if err := ctx.Err(); err != nil {
			<-m.ch
			drop()
			return nil,err
		}
		return sync.OnceFunc(func(){ <-m.ch; drop() }),nil
	case <-ctx.Done():
		drop()
		return nil,ctx.Err()
	}
}

'''+s[z:]
p.write_text(s)
