from pathlib import Path
import subprocess,sys
d=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2330'/'generate-test.py'),sys.argv[1],str(d)],check=True)
s=d.read_text().replace('MA2330SignedSidecarLayouts','MA2350SignedRangeArithmetic').replace('MA2330 row','MA2350 row')
def repl(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
repl('"io"','"io"\n"math/rand/v2"')
repl('defer ma2328Layout.Store(0)','defer ma2350Mode.Store(0)')
repl('ma2328Layout.Store(uint32(mode))','ma2350Mode.Store(uint32(mode))')
repl('idxSlots:=ma2330LayoutCheck(t,mode)','idxSlots:=len(remoteReadIndexes.m)')
repl('for rep := range 3 {','for rep := range 5 {')
a=s.index('func ma2330LayoutCheck(')
s=s[:a]+r'''
func TestMA2350SelectEquivalence(t *testing.T) {
 check:=func(r,c,p uint32){
  ar,ac,ab,ap:=rcSel(r,c,p)
  x,y,z,w:=ma2350SelectA(r,c,p)
  if x!=ar||y!=ac||z!=ab||w!=ap{t.Fatal("borrow select mismatch",r,c,p)}
  x,y,z,w=ma2350SelectB(r,c,p)
  if x!=ar||y!=ac||z!=ab||w!=ap{t.Fatal("wide select mismatch",r,c,p)}
 }
 for _,r:=range []uint32{0,1,rcTop-1,rcTop,1<<31,^uint32(0)}{
  for p:=range uint32(2048){
   cut:=(r>>rcProbBits)*p
   for _,c:=range []uint32{0,cut-1,cut,cut+1,r-1,r,^uint32(0)}{check(r,c,p)}
  }
 }
 rng:=rand.New(rand.NewPCG(2350,20261212))
 for range 262144{check(rng.Uint32(),rng.Uint32(),rng.Uint32()&2047)}
}

func TestMA2350CodecStateEquivalence(t *testing.T){
 var dict []byte
 for _,useDict:=range []bool{false,true}{
  e:=newLZRCEncoder()
  if useDict{dict=b5Text(77,32<<10);e.setDict(dict,nil)}
  for name,data:=range df23Inputs(){
   code,ok:=e.encodeBlock(nil,data,len(data)+len(data)/8+64)
   if !ok{t.Fatal("could not encode a control stream",name)}
   for _,cut:=range []int{len(code),len(code)-1}{
    var base lzrcModel
    base.reset()
    b:=make([]byte,len(dict)+len(data));copy(b,dict)
    err:=lzrcDecodePlain(b,len(dict),code[:cut],&base)
    for _,decode:=range []func([]byte,int,[]byte,*lzrcModel)error{lzrcDecodeMaskA,lzrcDecodeMaskB}{
     var m lzrcModel;m.reset()
     c:=make([]byte,len(dict)+len(data));copy(c,dict)
     e:=decode(c,len(dict),code[:cut],&m)
     if (err==nil)!=(e==nil){t.Fatal("validation changed",name,cut,useDict)}
     if err==nil&&(!bytes.Equal(b,c)||!bytes.Equal(b[len(dict):],data)||base!=m){t.Fatal("model or bytes changed",name,cut,useDict)}
    }
   }
  }
 }
}
'''
d.write_text(s)
