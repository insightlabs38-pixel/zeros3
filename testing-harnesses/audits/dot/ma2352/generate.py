from pathlib import Path
import re,sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func lzrcDecode(win')
z=s.index('// rcLit decodes',a)
body=s[a:z]
def sub(s,name,out):return re.sub(r'\b'+name+r'\b',out,s)
plain=sub(body,'lzrcDecode','lzrcDecodePlain')
variants=''
for suffix,dispatch in (('Typed3','ma2352Dispatch3'),('TypedAll','ma2352DispatchAll')):
 t=sub(body,'lzrcDecode','lzrcDecode'+suffix)
 variants+=sub(t,'rcTreeDec',dispatch)
wrapper=r'''
var ma2352Mode atomic.Uint32
func lzrcDecode(win []byte,start int,src []byte,m *lzrcModel)error{
 switch ma2352Mode.Load(){
 case 1:return lzrcDecodeTyped3(win,start,src,m)
 case 3:return lzrcDecodeTypedAll(win,start,src,m)
 default:return lzrcDecodePlain(win,start,src,m)
 }
}
func ma2352Dispatch3(t []uint16,n,rng,code uint32,in []byte,ip int)(uint32,uint32,int,uint32){
 if n==3{return ma2352Tree3((*[8]uint16)(t),rng,code,in,ip)}
 return rcTreeDec(t,n,rng,code,in,ip)
}
func ma2352DispatchAll(t []uint16,n,rng,code uint32,in []byte,ip int)(uint32,uint32,int,uint32){
 switch n{
 case 3:return ma2352Tree3((*[8]uint16)(t),rng,code,in,ip)
 case 6:return ma2352Tree6((*[64]uint16)(t),rng,code,in,ip)
 case 8:return ma2352Tree8((*[256]uint16)(t),rng,code,in,ip)
 }
 return rcTreeDec(t,n,rng,code,in,ip)
}
'''
template=r'''
func ma2352TreeN(p *[S]uint16,rng,code uint32,in []byte,ip int)(uint32,uint32,int,uint32){
 m:=uint32(1)
 pv:=uint32(p[1])
 for i:=1;i<N;i++{
  c0,c1:=uint32(p[(m<<1)&M]),uint32(p[(m<<1|1)&M])
  if rng<rcTop{rng,code,ip=rng<<8,code<<8|rcIn(in,ip),ip+1}
  var b uint32
  rng,code,b,p[m&M]=rcSel(rng,code,pv)
  m,pv=m<<1|b,c0
  if b!=0{pv=c1}
 }
 if rng<rcTop{rng,code,ip=rng<<8,code<<8|rcIn(in,ip),ip+1}
 var b uint32
 rng,code,b,p[m&M]=rcSel(rng,code,pv)
 return rng,code,ip,(m<<1|b)-S
}
'''
trees=''
for n in (3,6,8):
 # Tree nodes m below depth n can never exceed these masks; they bound the array indexes.
 trees+=template.replace('TreeN','Tree'+str(n)).replace('[S]','['+str(1<<n)+']').replace('i<N','i<'+str(n)).replace('&M','&'+str((1<<n)-1)).replace('-S','-'+str(1<<n))
p.write_text(s[:a]+wrapper+plain+variants+trees+s[z:])
