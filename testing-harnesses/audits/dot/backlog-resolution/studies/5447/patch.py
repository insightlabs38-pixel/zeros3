from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='''type factsLog struct {
	mu    sync.Mutex
	ready bool
	gen   [2]factsGen // the newer first
}'''
b='''type factsLog struct {
 mu sync.Mutex
 ready bool
 gen [2]factsGen // the newer first
 access uint64 // local request clock, no format change
 olderSeen map[factsKey]uint64 // bounded promotion history for the older file
}
const factsPromotionEntries = 8192'''
assert s.count(a)==1;s=s.replace(a,b)
a='''	l.open(s)
	for i := range l.gen {
		x, ok := l.gen[i].at[k]'''
b=''' l.open(s)
 if !s.sharedOpen {
  if l.access++;l.access==0{l.access=1;l.olderSeen=nil}
 }
 for i:=range l.gen{
  x,ok:=l.gen[i].at[k]'''
assert s.count(a)==1;s=s.replace(a,b)
a='''		if i == 1 {
			l.add(s, k, b[:x[1]])
		}
		return b[:x[1]]'''
b='''  if i==1&&!s.sharedOpen{l.promoteOld(s,k,b[:x[1]])}
  return b[:x[1]]'''
assert s.count(a)==1;s=s.replace(a,b)
a='''func (l *factsLog) put(s *Store, k factsKey, f *colFacts) { l.putRaw(s, k, f.encode()) }'''
b='''// A single scan of the older file need not append each payload again.
// Promote a recently repeated old hit; bound auxiliary metadata and retain
// stock promotion when that bound cannot track a new key. Held: mu.
func(l *factsLog)promoteOld(s *Store,k factsKey,b []byte){
 last,seen:=l.olderSeen[k]
 if seen&&l.access-last<=uint64(max(1,len(l.gen[0].at)))||!seen&&len(l.olderSeen)>=factsPromotionEntries{
  delete(l.olderSeen,k)
  l.add(s,k,b)
  return
 }
 if l.olderSeen==nil{l.olderSeen=map[factsKey]uint64{}}
 l.olderSeen[k]=l.access
}

func (l *factsLog) put(s *Store, k factsKey, f *colFacts) { l.putRaw(s, k, f.encode()) }'''
assert s.count(a)==1;s=s.replace(a,b)
a='''		l.gen[1] = *g
		*g = factsGen{at: map[factsKey][2]int64{}}'''
b='''  l.gen[1]=*g
  *g=factsGen{at:map[factsKey][2]int64{}}
  l.olderSeen=nil'''
assert s.count(a)==1;s=s.replace(a,b)
a='''	l.ready = false
}

// factsKeyOf names'''
b=''' l.ready=false
 l.olderSeen=nil
 l.access=0
}

// factsKeyOf names'''
assert s.count(a)==1;s=s.replace(a,b)
p.write_text(s)
