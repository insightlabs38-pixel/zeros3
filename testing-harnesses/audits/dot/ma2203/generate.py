from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (c *remoteDiskCache) put('); z=s.index('// drop clears page',a); q=s[a:z]
old='buf := make([]byte, len(data)+8)'
assert q.count(old)==1
q=q.replace(old,'''var buf []byte
 mode:=ma2203Mode.Load()
 if mode!=0 && len(data)<=ma2203ScratchBytes {
  var scratch *ma2203Scratch
  if mode==1 {
   scratch=ma2203Pool.Get().(*ma2203Scratch)
   defer ma2203Pool.Put(scratch)
  }else{
   select{case scratch=<-ma2203Free:default: scratch=ma2203New()}
   defer ma2203Return(scratch)
  }
  buf=scratch[:len(data)+8]
 }else{
  ma2203News.Add(1)
  buf=make([]byte,len(data)+8)
 }''')
extras='''const ma2203ScratchBytes = 16<<10
type ma2203Scratch [ma2203ScratchBytes+8]byte
var ma2203Mode atomic.Int32
var ma2203News atomic.Int64
var ma2203Free chan *ma2203Scratch
var ma2203Pool *sync.Pool

func ma2203New() *ma2203Scratch { ma2203News.Add(1);return new(ma2203Scratch) }
func ma2203Return(s *ma2203Scratch){select{case ma2203Free<-s:default:}}
func ma2203ResetScratch(mode int32){
 ma2203Mode.Store(mode)
 ma2203News.Store(0)
 ma2203Pool=&sync.Pool{New:func()any{return ma2203New()}}
 n:=0
 if mode==2 {n=2} else if mode==3 {n=8}
 ma2203Free=make(chan *ma2203Scratch,n)
}

'''
p.write_text(s[:a]+extras+q+s[z:])
