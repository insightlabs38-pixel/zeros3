from pathlib import Path
p=Path(__file__).resolve().parent;r=p.parent
s=(r/'lr437/src/zeros3.go').read_text().replace('lr437','lr438')
beg=s.index('// lr438SamplePack explores')
end=s.index('func (s *Store) screenRepackBenefit(',beg)
s=s[:beg]+(p/'helper.go.txt').read_text()+'\n'+s[end:]
s=s.replace('if lr438Sample.Load(){\n   savings,err:=lr438SamplePack(st,u,live,opt,res,&handles,&comp)', '''if mode:=lr438Sample.Load(); mode!=0 {
 var savings float64;var err error
 if mode==1{savings,err=lr438SamplePack(st,u,live,opt,res,&handles,&comp)}else{savings,err=lr438Dispersed(st,u,live,opt,res,&handles,&comp)}''')
assert 'savings,err=lr438Dispersed' in s
(p/'src/zeros3.go').write_text(s)
t=(r/'lr437/src/lr437_test.go').read_text().replace('lr437','lr438').replace('LR437','LR438')
start=t.index('var lr438Sample atomic.Bool')
end=t.index('\n\t\t\tt.Run(',start)
t=t[:start]+'''var lr438Sample atomic.Int32
func lr438Tiles(pattern string,tile int)[][]byte{
 var result [][]byte
 for i,b:=range pattern{
  raw:=genRandomBytes(int64(74223+i),tile)
  if b=='T'{
   var z bytes.Buffer
   for j:=0;z.Len()<tile;j++{fmt.Fprintf(&z,"region=%d seq=%d event=read-completed length=%d bucket=archive id=%08x\\n",i,j,12+j%109,(j*12739+i)%65521)}
   raw=z.Bytes()[:tile]
  }
  result=append(result,raw)
 }
 return result
}
func TestLR438RepackProbeLayout(t *testing.T){
 g1CDCSpecific(t,"layout")
 type shape struct{name string;parts [][]byte}
 var cases []shape
 for _,x:=range []struct{name,pat string}{
  {"shoulder-low","TRTTRRTRRRRRTTRR"},
  {"shoulder-high","RRTTTRRRTRTRRTTR"},
  {"periodic","RRTRRRTRRRTRRRTR"},
  {"split-bursts","TTRRRTTTTRRRTTRR"},
  {"center-gaps","TTTRRRRTTTRRRRTT"},
  {"center-peaks","RRRTRRRTTRRRTTRR"},
 } {
  cases=append(cases,shape{x.name,lr438Tiles(x.pat,512<<10)})
 }
 program,e:=os.ReadFile("../../recovery-df6970/src/zeros3.go");mustOK(t,e)
 archive,e:=os.ReadFile("../../lr430/inputs/curl-8.14.1.tar.gz");mustOK(t,e)
 for _,x:=range []struct{name string;shave int}{{"real-close-below",512<<10},{"real-close-above",128<<10}}{
  var mixed [][]byte
  for j:=0;j<9;j++ {
   n:=len(program)-x.shave
   mixed=append(mixed,archive[j*len(archive)/9:(j+1)*len(archive)/9],program[j*n/9:(j+1)*n/9])
  }
  cases=append(cases,shape{x.name,mixed})
 }
 for _,shape:=range cases{
  order,parts:=shape.name,shape.parts;frac:=-1
  for _,policy:=range []string{"all","screen","strata","dispersion"}{
   var mode int32
   if policy=="strata"{mode=1}else if policy=="dispersion"{mode=2}
   lr438Sample.Store(mode)'''+t[end:]
q='''_, e = s.PutObject("b", "archive.bin", raw, "application/octet-stream", nil)
				mustOK(t, e)'''
assert q in t
t=t.replace(q,'''total:=0
 for i,part:=range parts{
  _,e=s.PutObject("b",fmt.Sprintf("part-%02d",i),part,"application/octet-stream",nil);mustOK(t,e);total+=len(part)
 }''',1)
t=t.replace('int64(len(raw))/2','int64(total)/2').replace('n0, b0, len(raw)','n0, b0, total')
t=t.replace('policy == "screen" || policy == "strata"','policy != "all"')
t=t.replace('read := func(pos, n int, whole bool) {','read := func(i,pos,n int,whole bool) {\n raw:=parts[i]')
t=t.replace('"/b/archive.bin"','fmt.Sprintf("/b/part-%02d",i)')
a=t.index('\n\t\t\t\tread(0, len(raw), true)')
b=t.index('\n\t\t\t\treport, e :=',a)
t=t[:a]+'''
 for i,part:=range parts{
  read(i,0,len(part),true);read(i,len(part)/2,4096,false)
 }'''+t[b:]
t=t.replace('signed_ranges=4 signed_whole=1','signed_ranges=%d signed_whole=%d').replace('dt.Nanoseconds())','dt.Nanoseconds(),len(parts),len(parts))')
(p/'src/lr438_test.go').write_text(t)
