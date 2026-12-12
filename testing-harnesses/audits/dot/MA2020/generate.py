from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def swap(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
a='func (c *remoteDiskCache) put(name string, idx int64, data []byte) {'
swap(a,a+'''
 c.putWithScratch(name,idx,data,nil)
}

func (c *remoteDiskCache) putWithScratch(name string, idx int64, data []byte, scratch *[]byte) {
 if ma2020Stock.Load() { scratch=nil }
''')
swap('buf := make([]byte, len(data)+8)\n\tcopy(buf, data)', '''var buf []byte
 n:=len(data)+8
 if scratch==nil {buf=make([]byte,n)} else {
  if cap(*scratch)<n {*scratch=make([]byte,n)}
  buf=(*scratch)[:n]
 }
 copy(buf,data)''')
swap('var done []*remotePage\n\tfor _, idx := range owned {','var done []*remotePage\n var scratch []byte\n\tfor _, idx := range owned {')
swap('r.disk.put(name, idx, p.data)','r.disk.putWithScratch(name,idx,p.data,&scratch)')
swap('done := 0 // pages are published as they arrive','var scratch []byte\n done := 0 // pages are published as they arrive')
swap('r.disk.put(name, run[i].k.idx, run[i].data)','r.disk.putWithScratch(name,run[i].k.idx,run[i].data,&scratch)')
p.write_text(s.replace(a,'var ma2020Stock atomic.Bool\n\n'+a,1))
