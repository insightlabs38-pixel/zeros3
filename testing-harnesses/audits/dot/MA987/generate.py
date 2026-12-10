from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func sqliteEncode(');b=s.index('// sqliteRecipe is a parsed',a);r=s[a:b]
r='''func ma987FileSource(r io.ReaderAt)bool{
 for depth:=0;depth<4;depth++ {
  switch x:=r.(type){
  case *os.File:return true
  case *io.SectionReader:r,_,_=x.Outer()
  default:return false
  }
 }
 return false
}
'''+r
old='''	page := make([]byte, ps)
	var node []byte
	for i := int64(0); i < npages; i++ {
		if err := repReadFullAt(r, page, i*int64(ps)); err != nil {
			return nil, nil, err
		}'''
assert r.count(old)==1
r=r.replace(old,'''	page := make([]byte,ps)
 var win []byte
 var per int64
 if size>=1<<20&&ps<=1024 {
   ma987Seen.Add(1)
   if ma987FileSource(r){
    ma987Eligible.Add(1)
    if ma987Mode.Load(){
     per=(64<<10)/int64(ps);win=make([]byte,int(min(npages,per))*ps)
     ma987Applied.Add(1)
    }
   }
 }
 var node []byte
 for i:=int64(0);i<npages;i++{
  if win==nil {
   if err:=repReadFullAt(r,page,i*int64(ps));err!=nil{return nil,nil,err}
   ma987PageCalls.Add(1)
  }else{
   at:=i%per
   if at==0{
    end:=min(npages-i,per)*int64(ps)
    if err:=repReadFullAt(r,win[:end],i*int64(ps));err!=nil{return nil,nil,err}
    ma987PageCalls.Add(1)
   }
   page=win[at*int64(ps):(at+1)*int64(ps)]
  }''')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
