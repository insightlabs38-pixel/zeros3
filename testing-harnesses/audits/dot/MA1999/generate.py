from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (b *remoteBody) readIndex(');z=s.index('// spanReadable',a);v=s[a:z]
x=v.index('	f, err := os.Open(path)')
v=v[:x]+''' if ma1999Coalesce.Load(){
  return ma1999ColdRead(k,func()*remoteReadIndex{return b.ma1999ReadIndexMiss(path,k)})
 }
 return b.ma1999ReadIndexMiss(path,k)
}

func (b *remoteBody) ma1999ReadIndexMiss(path string,k remoteReadIndexKey)*remoteReadIndex {
 ma1999OpenCount.Add(1)
 if d:=ma1999OpenDelay.Load();d>0{time.Sleep(time.Duration(d))}
 c:=&remoteReadIndexes
'''+v[x:]
v+='''
var ma1999OpenCount,ma1999OpenDelay atomic.Int64
var ma1999Coalesce atomic.Bool
type ma1999Flight struct {
 done chan struct{}
 value *remoteReadIndex
}
var ma1999Flights struct {
 sync.Mutex
 m map[remoteReadIndexKey]*ma1999Flight
}
func ma1999ColdRead(k remoteReadIndexKey,load func()*remoteReadIndex)*remoteReadIndex{
 f:=&ma1999Flights
 f.Lock()
 if before:=f.m[k];before!=nil {
  f.Unlock()
  <-before.done
  return before.value
 }
 c:=&remoteReadIndexes
 c.Lock()
 hit:=c.m[k]
 c.Unlock()
 if hit!=nil{f.Unlock();return hit}
 p:=&ma1999Flight{done:make(chan struct{})}
 if f.m==nil{f.m=make(map[remoteReadIndexKey]*ma1999Flight)}
 f.m[k]=p
 f.Unlock()
 p.value=load()
 f.Lock()
 delete(f.m,k)
 close(p.done)
 f.Unlock()
 return p.value
}
'''
p.write_text(s[:a]+v+s[z:])
