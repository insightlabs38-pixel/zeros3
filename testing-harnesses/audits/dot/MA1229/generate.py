from pathlib import Path
p=Path(__file__).resolve().parent/'src/zeros3.go'
s=p.read_text()
old='return st.readRemoteSpan(sum, loc, b, off, n, tr)'
assert s.count(old)==1
s=s.replace(old,'return st.readRemoteSpan(sum, loc, b, off, n, tr, fds)',1)
old='func (st *packState) readRemoteSpan(sum [32]byte, loc packLoc, b *remoteBody, off, n int64, tr *packTrace) ([]byte, int64, error) {'
assert s.count(old)==1
s=s.replace(old,old.replace('tr *packTrace)', 'tr *packTrace, fds *packFDCache)'),1)
a=s.index('func (st *packState) readRemoteSpan(')
b=s.index('\n}',a)+2
f=s[a:b]
x='''f, err := openPack(path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()'''
y='''var f *packFile
 if ma1229Borrow.Load()&&fds!=nil{
  d,err:=fds.get(path)
  if err!=nil{return nil,0,err}
  if d.f.body==b{
   f=d.f
   ma1229Loans.Add(1)
   defer fds.put(d)
  }else{
   ma1229Mismatch.Add(1);fds.put(d)
  }
 }
 if f==nil{
  var err error
  f,err=openPack(path)
  if err!=nil{return nil,0,err}
  defer f.Close()
 }'''
assert f.count(x)==1
p.write_text(s[:a]+f.replace(x,y,1)+s[b:])
