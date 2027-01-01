"""Native static LZ block extraction. Count actual validated commands.
Decode the native writer's blocks at three scales. The observations
describe these blocks only, independently of pack codec selection."""
import sys
from pathlib import Path
s=Path('zeros3.go').read_text()
def body(tag):
    a=s.index(tag)
    return s[a:s.index('\n}',a)+2]
print('''package main
import ("bytes";"crypto/sha256";"encoding/binary";"fmt";"math";"math/bits";"os";"runtime";"slices";"sync";"syscall";"time";"unsafe")
var _=syscall.Rusage{}
var _=time.Second
var _=unsafe.Sizeof(0)
''')
print(body('type pdHuffScratch struct'),body('func pdHuffLens('),sep='\n')
a=s.index('const (\n\tscBits')
b=s.index('\n}',s.index('func scCopy('))+2
print(s[a:b])
if len(sys.argv)>1:
    trial=Path(sys.argv[1]).read_text()
    i=trial.index('func scCopy(')
    stop=trial.index('\n}',i)+2
    print(body('func (d *scDecoder) lz(').replace(' lz(',' trial(').replace('scCopy(','moveCopy('))
    print(trial[i:stop].replace('scCopy(','moveCopy('))
    lab=Path(__file__).with_name('staticfit.go.txt').read_text()
    lab=lab.replace('trialDecoder','scDecoder').replace('z.lz','z.trial').replace('cost(z.lits, z.tok, z.cls)','cost(z.lits, z.tok, z.cls)+4*(cap(z.dist)+cap(z.lls)+cap(z.mls))')
    print(lab)
    sys.exit()
print(r'''
func main(){
 runtime.GOMAXPROCS(1)
 var enc scEncoder
 var dec scDecoder
 for _,path:=range os.Args[1:]{
   file,err:=os.ReadFile(path)
   if err!=nil{panic(err)}
   for _,width:=range []int{64<<10,256<<10,2<<20}{
      n:=min(16,len(file)/width)
      if n<2{panic("short")}
      out:=make([]byte,width)
      var tokens,lit,mlen,tiny,split,under,extend,beyond,sim,repeat,ones int
      var low [16]int
      for i:=range n{
        off:=i*(len(file)-width)/(n-1)
        p:=file[off:off+width]
        b:=enc.block(nil,p)
        if !dec.lz(out,b)||!bytes.Equal(out,p){panic("decode")}
        nl,w:=binary.Uvarint(b)
        ns,_:=binary.Uvarint(b[w:])
        l,r:=0,0
        for j:=range int(ns){
          t,d:=dec.tok[j],int(dec.dist[j])
          a,m:=int(t>>4&3),int(t&15)+2
          if a==3{a+=int(dec.lls[l]);l++}
          if m==17{m+=int(dec.mls[r]);r++}
          tokens++
          if a<=8&&m<=8&&d>=8{tiny++}
          if d<16{low[d]++;if d>=m{split++}}
          if d<m{under++}
          if a>16||m>16{extend++}
          if d<=a{beyond++}
          if d>=16&&a<=16&&m<=16{sim++}
          if t>>6<3{repeat++}
          if d==1&&m>16{ones++}
          mlen+=m
        }
        lit+=int(nl)
      }
      if lit+mlen!=n*width{panic("length sum")}
      fmt.Printf("file=%s sha=%x width=%d n=%d tokens=%d literals=%d match=%d tiny=%d shortDisjoint=%d overlap=%d extended=%d sourceLiteral=%d short16=%d repeat=%d ones=%d low=%v\n",path,sha256.Sum256(file),width,n,tokens,lit,mlen,tiny,split,under,extend,beyond,sim,repeat,ones,low)
   }
 }
 fmt.Println("PASS")
}
''')
