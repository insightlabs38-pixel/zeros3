"""Run balanced triplets on the identical BPI fixture. All network handlers,
worker reservations and side requests join between cells. No per-policy
reset of allocator pools or cache. Treat first triplet as warmup."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
src=p/'zeros3.go'
s=src.read_text()
a='var compMode = os.Getenv("OUTPUT_POLICY")'
assert s.count(a)==1
s=s.replace(a,'''var activePolicy atomic.Value
func init(){activePolicy.Store(os.Getenv("OUTPUT_POLICY"))}
func policyNow()string{return activePolicy.Load().(string)}''')
s=s.replace('compMode ==','policyNow() ==')
assert 'compMode' not in s
src.write_text(s)
src=p/'lab.go'
s=src.read_text().replace('compMode','policyNow()')
a='for _, spec := range strings.Fields(os.Getenv("CASES")) {'
assert s.count(a)==1
s=s.replace(a,'''ticks:=func()(total,steal int64){
  q,e:=os.ReadFile("/proc/stat")
  if e!=nil{t.Fatal(e)}
  f:=strings.Fields(strings.SplitN(string(q),"\\n",2)[0])
  for i:=1;i<=8;i++{
    v,e:=strconv.ParseInt(f[i],10,64)
    if e!=nil{t.Fatal(e)}
    total+=v
    if i==8{steal=v}
  }
  return
}
for i, arg:=range strings.Fields(os.Getenv("CASES")){
  mode,spec,ok:=strings.Cut(arg,":")
  if !ok || (mode!="base"&&mode!="roll"&&mode!="wave"){t.Fatal(arg)}
  activePolicy.Store(mode)
  fmt.Printf("block=%d position=%d arm=%s\\n",i/3,i%3,mode)
  n0,s0:=ticks()''')
a='after := current()'
assert s.count(a)==1
s=s.replace(a,a+'''
 n1,s1:=ticks()
 fmt.Printf("ticks=%d steal=%d\\n",n1-n0,s1-s0)''')
src.write_text(s)
