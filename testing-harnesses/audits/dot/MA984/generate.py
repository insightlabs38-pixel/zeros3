from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func sqliteEncode(');b=s.index('// sqliteRecipe is a parsed',a);r=s[a:b]
old='''	page := make([]byte, ps)
	var node []byte
	for i := int64(0); i < npages; i++ {
		if err := repReadFullAt(r, page, i*int64(ps)); err != nil {
			return nil, nil, err
		}'''
assert r.count(old)==1
r=r.replace(old,'''	page := make([]byte,ps)
 windowN:=ma984Window.Load()
 var window []byte
 var per int64
 if windowN>int64(ps)&&size>=1<<20&&ps<=1024{
  per=windowN/int64(ps)
  window=make([]byte,int(min(per,npages))*ps)
 }
 var node []byte
 for i:=int64(0);i<npages;i++{
  if window==nil {
   if err:=repReadFullAt(r,page,i*int64(ps));err!=nil{return nil,nil,err}
  }else{
   at:=i%per
   if at==0 {
    n:=min(npages-i,per)*int64(ps)
    if err:=repReadFullAt(r,window[:n],i*int64(ps));err!=nil{return nil,nil,err}
   }
   page=window[at*int64(ps):(at+1)*int64(ps)]
  }''')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
