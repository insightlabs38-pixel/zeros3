from pathlib import Path
p=Path(__file__).resolve().parent;r=p.parent
s=(r/'recovery-df6970/src/zeros3.go').read_text()
a=s.index('func (s *Store) screenRepackBenefit(');b=s.index('\n}',a)+2
f=s[a:b]
begin='\t\t\tvar rawLive, probeIn, probeOut int64'
end='\n\t\t}\n\t\tif freed >= need'
a1=f.index(begin);a2=f.index(end,a1)
old=f[a1:a2]
new='''if lr437Sample.Load(){
   savings,err:=lr437SamplePack(st,u,live,opt,res,&handles,&comp)
   if err!=nil{keep=append(keep,u);continue}
   freed+=savings
 }else{
 '''+old+'\n }'
s=s[:a]+f[:a1]+new+f[a2:]+s[b:]
tag='func (s *Store) screenRepackBenefit('
s=s.replace(tag,(p/'helper.go.txt').read_text()+'\n\n'+tag,1)
(p/'src/zeros3.go').write_text(s)
t=(r/'lr436/src/lr436_test.go').read_text().replace('lr436','lr437').replace('LR436','LR437')
t=t.replace('"net/http/httptest"','"net/http/httptest"\n "os"\n "sync/atomic"')
a=t.index('func TestLR437RepackProbeLayout')
b=t.index('t.Run(',a)
t=t[:a]+'''var lr437Sample atomic.Bool
func TestLR437RepackProbeLayout(t *testing.T){
 g1CDCSpecific(t,"layout")
 type shape struct{frac int;order string;raw []byte;policies []string}
 var cases []shape
 for _,frac:=range []int{0,30,60,100}{
  orders:=[]string{"front","back","stripe"}
  if frac==0||frac==100{orders=orders[:1]}
  for _,order:=range orders{cases=append(cases,shape{frac,order,lr437Corpus(frac,order),[]string{"strata"}})}
 }
 program,e:=os.ReadFile("../../recovery-df6970/src/zeros3.go");mustOK(t,e)
 archive,e:=os.ReadFile("../../lr430/inputs/curl-8.14.1.tar.gz");mustOK(t,e)
 cases=append(cases,shape{-1,"real-front",append(append([]byte(nil),program...),archive...),[]string{"all","screen","strata"}})
 cases=append(cases,shape{-1,"real-back",append(append([]byte(nil),archive...),program...),[]string{"all","screen","strata"}})
 for _,shape:=range cases{
  frac,order,raw:=shape.frac,shape.order,shape.raw
  for _,policy:=range shape.policies{
   lr437Sample.Store(policy=="strata")
   '''+t[b:]
assert t.endswith('\n}\n')
# Original test had one extra nested range loop.
a=t.rfind('\n\t\t}\n\t}\n}')
assert a>=0
t=t[:a]+t[a:].replace('\n\t\t}\n\t}\n}','\n\t}\n}',1)
t=t.replace('if policy == "screen" {','if policy == "screen" || policy=="strata" {',1)
(p/'src/lr437_test.go').write_text(t)
