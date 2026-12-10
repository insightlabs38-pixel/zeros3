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
r=r.replace(old,'''	page:=make([]byte,ps)
 mode:=ma986Window.Load()
 if ps>1024||size<1<<20{mode=0}
 reuse:=mode&2!=0
 batched:=mode&1!=0
 var start,per int64
 var win []byte
 if reuse{start=1}
 if batched{
  per=(64<<10)/int64(ps)
  win=make([]byte,int(min(per,npages-start))*ps)
 }
 var node []byte
 for i:=int64(0);i<npages;i++{
  at:=i*int64(ps)
  if reuse&&i==0{
   copy(page,hdr[:])
   if err:=repReadFullAt(r,page[len(hdr):],int64(len(hdr)));err!=nil{return nil,nil,err}
  }else if !batched{
   if err:=repReadFullAt(r,page,at);err!=nil{return nil,nil,err}
  }else{
   index:=(i-start)%per
   if index==0 {
    n:=min(per,npages-i)*int64(ps)
    if err:=repReadFullAt(r,win[:n],at);err!=nil{return nil,nil,err}
   }
   page=win[index*int64(ps):(index+1)*int64(ps)]
  }''')
s=s[:a]+r+s[b:]
anchor='''func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
	if f.body == nil {
		return f.File.ReadAt(p, off)
	}
'''
assert s.count(anchor)==1
s=s.replace(anchor,'''func (f *packFile) ReadAt(p []byte,off int64)(int,error){
 if f.body==nil{
   n,e:=f.File.ReadAt(p,off)
   ma986PackCalls.Add(1)
   ma986PackBytes.Add(int64(n))
   return n,e
 }
''')
(p/'src'/'zeros3.go').write_text(s)
q=(p.parent/'ma984/src/ma984_test.go').read_text().replace('MA984','MA986').replace('ma984','ma986').replace('../stores/','../../ma984/stores/')
a=q.index('func TestMA986Prepare');b=q.index('func TestMA986Manifest')
q=q[:a]+q[b:]
q=q.replace('var ma986Window atomic.Int64','var ma986Window, ma986PackCalls, ma986PackBytes atomic.Int64')
old='''	if arm == "window" {
		ma986Window.Store(64 << 10)
	} else {
		ma986Window.Store(0)
	}'''
assert q.count(old)==1
q=q.replace(old,'''mode:=int64(0)
 switch arm{
 case "batch": mode=1
 case "prefix": mode=2
 case "prefix-batch": mode=3
 case "baseline-a","baseline-b":
 default:t.Fatal("unknown arm",arm)
 }
 ma986Window.Store(mode)''')
q=q.replace('cs, ws := ma986CPU(), time.Now()','p0,c0:=ma986PackBytes.Load(),ma986PackCalls.Load()\n cs, ws := ma986CPU(), time.Now()')
q=q.replace('read=%d B=%d','read=%d packB=%d packCalls=%d B=%d').replace('repeat, calls, read, z.TotalAlloc','repeat, calls, read, ma986PackBytes.Load()-p0, ma986PackCalls.Load()-c0, z.TotalAlloc')
(p/'src'/'ma986_test.go').write_text(q)
