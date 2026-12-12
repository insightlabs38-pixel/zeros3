from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new)
rep('if ma1786Arm==2 && opt.ma1785UnknownPack','if ma1786Arm>=2 && opt.ma1785UnknownPack')
rep('opt.ma1785UnknownPack&&ma1786Arm==2','opt.ma1785UnknownPack&&ma1786Arm>=2')
rep('if ma1786Arm==2{','if ma1786Arm>=2{')
a=s.index('func (s *Store) ingestStream(');b=s.index('func (s *Store) ingestPipelined',a)
x=s[a:b]
def local(o,n):
 global x
 assert x.count(o)==1,o
 x=x.replace(o,n)
local('''c=newCDCChunker(r)
  defer c.release()
  if err:=c.ma1786Prefix(ma1785Threshold);err!=nil{return ingestResult{},fmt.Errorf("chunking failed: %w",err)}
  opt.ma1785UnknownPack=c.end>=ma1785Threshold''','''c=newCDCChunker(r)
  need:=ma1785Threshold
  if ma1786Arm==4 {need=len(c.buf)}
  if err:=c.ma1786Prefix(need);err!=nil{c.release();return ingestResult{},fmt.Errorf("chunking failed: %w",err)}
  opt.ma1785UnknownPack=c.end>=ma1785Threshold
  if ma1786Arm==4 && c.eof && c.end>0 && s.segFor(ingestOptions{size:int64(c.end)}){
   opt.size=int64(c.end)
   opt.ma1785UnknownPack=false
  }''')
local('c = newOwnedCDCChunker(r, int(opt.size))','if c==nil{c = newOwnedCDCChunker(r, int(opt.size))}else{c.owned=true}')
local('''if c == nil {
		c = newCDCChunker(r)
		defer c.release()
	}''','''if c==nil{c=newCDCChunker(r)}
 if _,segment:=sink.(*segSink);!segment{defer c.release()}''')
s=s[:a]+x+s[b:]
p.write_text(s)
