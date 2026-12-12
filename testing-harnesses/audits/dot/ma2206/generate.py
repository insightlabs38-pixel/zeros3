from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (c *remoteDiskCache) put('); z=s.index('// drop clears page',a); q=s[a:z]
old='buf := make([]byte, len(data)+8)'
assert q.count(old)==1
q=q.replace(old,'''var buf []byte
 mode:=ma2206Mode.Load()
 if mode!=0 && len(data)<=ma2206ScratchBytes {
  var scratch *ma2206Scratch
  if mode==1 {
   scratch=ma2206Pool.Get().(*ma2206Scratch)
   defer ma2206Pool.Put(scratch)
  }else{
   select{case scratch=<-ma2206Free:default: scratch=ma2206New()}
   defer ma2206Return(scratch)
  }
  buf=scratch[:len(data)+8]
 }else{
  ma2206News.Add(1)
  buf=make([]byte,len(data)+8)
 }''')
extras='''const ma2206ScratchBytes = 16<<10
type ma2206Scratch [ma2206ScratchBytes+8]byte
var ma2206Mode atomic.Int32
var ma2206News atomic.Int64
var ma2206Free chan *ma2206Scratch
var ma2206Pool *sync.Pool

func ma2206New() *ma2206Scratch { ma2206News.Add(1);return new(ma2206Scratch) }
func ma2206Return(s *ma2206Scratch){select{case ma2206Free<-s:default:}}
func ma2206ResetScratch(mode int32){
 ma2206Mode.Store(mode)
 ma2206News.Store(0)
 ma2206Pool=&sync.Pool{New:func()any{return ma2206New()}}
 n:=0
 if mode==2 {n=2} else if mode==3 {n=8} else if mode==4 {n=4}
 ma2206Free=make(chan *ma2206Scratch,n)
}

'''
p.write_text(s[:a]+extras+q+s[z:])
