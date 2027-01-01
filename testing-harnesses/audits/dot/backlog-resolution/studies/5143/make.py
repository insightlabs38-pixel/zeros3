from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,(a[:100],s.count(a));s=s.replace(a,b,1)
sub('recLockStable int\n}', 'recLockStable int\n\trecStableSlots sync.Map // permanent slots: direct lookup, never evicted\n}')
a='''if m.stable {
		ch := m.ch
		st.recLocksMu.Unlock()
		if done == nil {
			ch <- struct{}{}
			return func() { <-ch }, nil
		}
		select {
		case ch <- struct{}{}:
			if e := ctx.Err(); e != nil {
				<-ch
				return nil, e
			}
			return func() { <-ch }, nil
		case <-done:
			return nil, ctx.Err()
		}
	}'''
b='''if m.stable {
        st.recLocksMu.Unlock()
        return recStableAcquire(ctx,done,m.ch)
    }'''
sub(a,b)
sub('st := &s.vols\n\tst.recLocksMu.Lock()', '''st := &s.vols
    if x,ok:=st.recStableSlots.Load(id);ok {
        // Permanent cohort channel identity never changes, even during
        // dynamic registry trim or a burst of unrelated collection IDs.
        return recStableAcquire(ctx,done,x.(chan struct{}))
    }
    st.recLocksMu.Lock()''')
sub('m.stable = true\n\t\t\tst.recLockStable++','m.stable = true\n\t\t\tst.recLockStable++\n\t\t\tst.recStableSlots.Store(id,m.ch)')
insert='''func recStableAcquire(ctx context.Context,done <-chan struct{},ch chan struct{})(func(),error){
 if done==nil{ch<-struct{}{};return func(){<-ch},nil}
 select{
 case ch<-struct{}{}:
    if e:=ctx.Err();e!=nil{<-ch;return nil,e};return func(){<-ch},nil
 case <-done:return nil,ctx.Err()
 }
}

'''
sub('func (s *Store) recLockFor(ctx context.Context, id string) (func(), error) {',insert+'func (s *Store) recLockFor(ctx context.Context, id string) (func(), error) {')
Path(sys.argv[2]).write_text(s)
