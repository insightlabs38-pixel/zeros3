from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (b *remoteBody) readIndex('); z=s.index('// spanReadable',a)
q=s[a:z].replace('readIndex(path string) *remoteReadIndex {','readIndex(path string) (result *remoteReadIndex) {')
old='\tc.Unlock()\n\tf, err := os.Open(path)'
assert q.count(old)==1
q=q.replace(old,''' if ma2194Mode.Load() {
  if f := ma2194Flights[k]; f != nil {
   ma2194Joined.Add(1)
   c.Unlock()
   <-f.done
   return f.index
  }
  f := &ma2194Flight{done: make(chan struct{})}
  ma2194Flights[k] = f
  defer func() {
   c.Lock()
   f.index = result
   delete(ma2194Flights,k)
   close(f.done)
   c.Unlock()
  }()
 }
 c.Unlock()
 ma2194Opened.Add(1)
 f, err := os.Open(path)''')
q=q.replace('ri, err := parseRemoteReadIndex(buf)','ma2194Parsed.Add(1)\n ma2194Read.Add(int64(len(buf)))\n ri, err := parseRemoteReadIndex(buf)')
extra='''type ma2194Flight struct { done chan struct{}; index *remoteReadIndex }
var ma2194Flights = map[remoteReadIndexKey]*ma2194Flight{} // remoteReadIndexes lock
var ma2194Mode atomic.Bool
var ma2194Joined, ma2194Opened, ma2194Parsed, ma2194Read atomic.Int64

'''
p.write_text(s[:a]+extra+q+s[z:])
