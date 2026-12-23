"""Standalone comparison of actual header parsers. From root, pass J source path."""
from pathlib import Path
import os,re,subprocess,sys,tempfile
old=subprocess.check_output(['git','show','bf76180256517d8539d666672e6a37e0b36e8dad:zeros3.go'],text=True)
new=Path(sys.argv[1]).read_text()
def extract(code,name):
    a=code.index('\n'+name)+1
    return code[a:code.index('\n}',a)+2]
def shared(s):
    defs=['type xdFrame struct','type xdBaseRef struct','type xdHeader struct','func xdModeValid(']
    const=re.findall(r'(?m)^\s*(xd(?:Magic|MaxObject|MaxFrames|MaxBases|Version\w*|Mode\w*)\s+= [^\n]*)$',s)
    return 'const (\n'+'\n'.join(const)+'\n)\n'+re.search(r'(?m)^var errDelta = .*',s)[0]+'\n'+'\n'.join(extract(s,n) for n in defs)
assert shared(old)==shared(new)
def parser(s):
    return extract(s,'func xdParseHeader(')
prefix='package main\nimport ("encoding/binary";"errors";"fmt";"reflect";"runtime";"time")\n'
code=prefix+shared(old)+'\n'+parser(old).replace('xdParseHeader','baseline')+'\n'+parser(new)
code+=r"""
func makeTable(count int, ver byte) []byte {
 b:=append([]byte(xdMagic),ver)
 b=binary.AppendUvarint(b,uint64(count*315))
 b=append(b,make([]byte,33)...)
 b=binary.AppendUvarint(b,uint64(count))
 for i:=range count{
  b=binary.AppendUvarint(b,315)
  b=append(b,byte(i%2))
  b=binary.AppendUvarint(b,uint64(1+i*131%2053))
 }
 return b
}
var sink xdHeader
func run(name string,b []byte, repeat int, parse func([]byte)(xdHeader,bool,error)) {
 runtime.GC()
 var a,z runtime.MemStats
 runtime.ReadMemStats(&a)
 start:=time.Now()
 for range repeat {
  h,more,e:=parse(b)
  if more||e!=nil {panic("complete header")}
  sink=h
 }
 dur:=time.Since(start)
 runtime.ReadMemStats(&z)
 fmt.Printf("arm=%s frames=%d reps=%d nsOp=%d bytesOp=%d allocOp=%d\n",name,len(sink.frames),repeat,dur.Nanoseconds()/int64(repeat),(z.TotalAlloc-a.TotalAlloc)/uint64(repeat),(z.Mallocs-a.Mallocs)/uint64(repeat))
}
func main(){
 n:=0
 for _,count:=range []int{1,16,63,64,65,77,521,11476,32771}{
  for ver:=byte(1);ver<=5;ver++ {
   b:=makeTable(count,ver)
   for off:=0;;off=min(len(b),off+max(1,len(b)/200)) {
    x,m,e:=baseline(b[:off])
    y,k,f:=xdParseHeader(b[:off])
    if m!=k||e!=f||!m&&e==nil&&!reflect.DeepEqual(x,y){panic("header differential")}
    n++
    if off==len(b){break}
   }
  }
 }
 fmt.Println("verified headers and prefixes",n)
 for _,count:=range []int{1,64,65,11476,32771}{
  b:=makeTable(count,1)
  for _,arm:=range "HJJH"{
   f:=baseline
   if arm=='J'{f=xdParseHeader}
   run(string(arm),b,max(8,200000/count),f)
  }
 }
}
"""
with tempfile.TemporaryDirectory(dir=os.environ['TMPDIR']) as d:
    p=Path(d)/'table.go'
    p.write_text(code)
    subprocess.run(['go','run',str(p)],check=True)
