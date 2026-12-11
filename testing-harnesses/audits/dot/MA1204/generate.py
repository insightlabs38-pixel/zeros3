from pathlib import Path
p=Path(__file__).resolve().parent/'src/zeros3.go'
s=p.read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('kept := owned[:0]\n\t\tfor _, idx := range owned {','''kept := owned[:0]
  var scratch []byte
  var work *[]byte
  if ma1204Stack.Load(){work=&scratch}
  for _, idx := range owned {''')
one('r.disk.get(name, idx, int(min(remotePageBytes, size-idx*remotePageBytes)))','r.disk.getWithScratch(name, idx, int(min(remotePageBytes, size-idx*remotePageBytes)),work)')
a='func (c *remoteDiskCache) get(name string, idx int64, n int) ([]byte, bool) {'
one(a,a+'''
 return c.getWithScratch(name,idx,n,nil)
}
func (c *remoteDiskCache) getWithScratch(name string,idx int64,n int,work *[]byte)([]byte,bool){''')
one('buf := make([]byte, n+8)\n\tif _, err := fh.ReadAt(buf, idx*c.slot());', '''var buf []byte
 if work==nil{buf=make([]byte,n+8)}else{
  if cap(*work)<n+8{*work=make([]byte,n+8)}
  buf=(*work)[:n+8]
 }
 if _, err := fh.ReadAt(buf, idx*c.slot());''')
one('c.stats.DiskHits.Add(1)\n\treturn buf[:n:n], true','c.stats.DiskHits.Add(1)\n if work!=nil{*work=nil}\n return buf[:n:n],true')
p.write_text(s)
