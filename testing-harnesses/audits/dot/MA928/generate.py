from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('func gitTable(c *repCall)')
b=s.index('type gitDecoder',a)
r=s[a:b]
needle='t, err := readTable(c, len(c.Rep.Members), maxGitTable)'
assert r.count(needle)==1
r=r.replace(needle,'t, err := ma928GitTableBytes(c)')
helper='''func ma928GitTableBytes(c *repCall) ([]byte,error) {
 n:=len(c.Rep.Members)
 mode:=ma928Mode.Load()
 if n==1 && mode&1!=0 {
  if c.Rep.Members[0].Role!=repStored{return nil,fmt.Errorf("%w: table member %d is not a stored component",errRepCorrupt,0)}
  v,err:=c.member(0);if err!=nil{return nil,err}
  if int64(len(v))>maxGitTable{return nil,fmt.Errorf("%w: table over %d bytes",errRepLimit,maxGitTable)}
  ma928Taken.Add(1)
  return v,nil
 }
 if n<2 || mode&2==0{return readTable(c,n,maxGitTable)}
 var bytes int64
 for _,m:=range c.Rep.Members{
  if m.Size<0||m.Size>maxGitTable-bytes{return readTable(c,n,maxGitTable)}
  bytes+=m.Size
 }
 if bytes<32<<10||bytes>8<<20{return readTable(c,n,maxGitTable)}
 buf:=make([]byte,0,int(bytes))
 for i:=range c.Rep.Members {
  if c.Rep.Members[i].Role!=repStored{return nil,fmt.Errorf("%w: table member %d is not a stored component",errRepCorrupt,i)}
  v,err:=c.member(i);if err!=nil{return nil,err}
  if int64(len(buf))+int64(len(v))>maxGitTable{return nil,fmt.Errorf("%w: table over %d bytes",errRepLimit,maxGitTable)}
  buf=append(buf,v...)
 }
 ma928Taken.Add(1)
 return buf,nil
}
\n'''
(p/'src/zeros3.go').write_text(s[:a]+helper+r+s[b:])
