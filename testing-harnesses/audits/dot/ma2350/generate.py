from pathlib import Path
import re,sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func lzrcDecode(win')
z=s.index('// ---- range encoder',a)
base=s[a:z]
names=['lzrcDecode','rcLit','rcMatchedLit','rcTreeDec','rcReverseDec']
def member(text,name,repl):
 return re.sub(r'\b'+name+r'\b',repl,text)
def variant(suffix,sel):
 t=base
 for name in names:t=member(t,name,name+suffix)
 return member(t,'rcSel',sel)
wrapper=r'''
var ma2350Mode atomic.Uint32
func lzrcDecode(win []byte,start int,src []byte,m *lzrcModel)error {
 switch ma2350Mode.Load(){
 case 1:return lzrcDecodeMaskA(win,start,src,m)
 case 3:return lzrcDecodeMaskB(win,start,src,m)
 default:return lzrcDecodePlain(win,start,src,m)
 }
}

// Sub32's borrow is one exactly when the lower interval won.
func ma2350SelectA(rng,code,pv uint32)(uint32,uint32,uint32,uint16){
 bound:=(rng>>rcProbBits)*pv
 reduced,borrow:=bits.Sub32(code,bound,0)
 mask:=uint32(0)-borrow
 rest:=rng-bound
 r:=rest^((rest^bound)&mask)
 c:=reduced^((reduced^code)&mask)
 return r,c,1-borrow,uint16(pv-(pv+rcOffset&mask)>>rcMoveBits)
}

// Widening the subtraction exposes the same borrow in the high bit.
func ma2350SelectB(rng,code,pv uint32)(uint32,uint32,uint32,uint16){
 bound:=(rng>>rcProbBits)*pv
 delta:=uint64(code)-uint64(bound)
 borrow:=uint32(delta>>63)
 mask:=uint32(0)-borrow
 bit:=1-borrow
 r:=(bound&mask)|((rng-bound)&^mask)
 c:=code-(bound&^mask)
 return r,c,bit,uint16(pv-(pv+rcOffset&mask)>>rcMoveBits)
}

'''
plain=member(base,'lzrcDecode','lzrcDecodePlain')
p.write_text(s[:a]+wrapper+plain+variant('MaskA','ma2350SelectA')+variant('MaskB','ma2350SelectB')+s[z:])
