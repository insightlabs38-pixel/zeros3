from pathlib import Path
import subprocess,sys
d=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2350'/'generate-test.py'),sys.argv[1],str(d)],check=True)
s=d.read_text().replace('MA2350SignedRangeArithmetic','MA2352SignedTypedTree').replace('MA2350 row','MA2352 row').replace('ma2350Mode','ma2352Mode').replace('MA2350CodecStateEquivalence','MA2352CodecStateEquivalence').replace('lzrcDecodeMaskA','lzrcDecodeTyped3').replace('lzrcDecodeMaskB','lzrcDecodeTypedAll')
a=s.index('func TestMA2350SelectEquivalence(');z=s.index('func TestMA2352CodecStateEquivalence',a);s=s[:a]+s[z:]
s+=r'''
func TestMA2352TypedTreeState(t *testing.T) {
 rng:=rand.New(rand.NewPCG(2352,20261212))
 in:=make([]byte,16)
 for _,nb:=range []uint32{3,6,8}{
  for range 20000{
   r:=rcTop+rng.Uint32()%(^uint32(0)-rcTop)
   c:=rng.Uint32()%r
   p:=make([]uint16,1<<nb)
   for i:=range p{p[i]=uint16(1+rng.Uint32()%2047)}
   for i:=range in{in[i]=byte(rng.Uint32())}
   base:=slices.Clone(p)
   br,bc,bi,bv:=rcTreeDec(base,nb,r,c,in,0)
   for _,candidate:=range []func([]uint16,uint32,uint32,uint32,[]byte,int)(uint32,uint32,int,uint32){ma2352Dispatch3,ma2352DispatchAll}{
    copyP:=slices.Clone(p)
    cr,cc,ci,cv:=candidate(copyP,nb,r,c,in,0)
    if cr!=br||cc!=bc||ci!=bi||cv!=bv||!slices.Equal(copyP,base){t.Fatal("typed tree changed coder state",nb)}
   }
  }
 }
}
'''
d.write_text(s)
