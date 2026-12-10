from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'lr403/receipt_test.go').read_text().replace('lr403','lr404').replace('LR403','LR404').replace('../../lr404/fixtures/','../../lr403/fixtures/')
a=s.index('func lr404Part(');b=s.index('func lr404Encode(',a)
s=s[:a]+'''func lr404Part(r uint32, prefix, shift int)(sym,tail int) {
 l:=bits.Len32(r)
 if l==0{return shift*4,0}
 a:=min(prefix,l-1);tail=l-1-a
 return 4*(l+shift)+(int(r>>tail)-(1<<a)),tail
}
const lr404Symbols=384
'''+s[b:]
s=s.replace('ctx,prefix int)([]byte','ctx,prefix,shift int)([]byte',1).replace('syms:=make([]uint8,n)','syms:=make([]uint16,n)',1)
old='''  a:=ncNumcoreLE(r,w,i);s,k:=lr404Part(a,prefix)
  syms[i]=uint8(s);hist'''
new='''  a:=ncNumcoreLE(r,w,i);s,k:=lr404Part(a,prefix,shift*int(ex[i]))
  syms[i]=uint16(s);hist'''
assert s.count(old)==1
s=s.replace(old,new,1)
s=s.replace('o:=[]byte{byte(ctx),byte(prefix),byte(eb)}','o:=[]byte{byte(ctx),byte(prefix),byte(eb),byte(shift)}')
s=s.replace('if len(buf)<3','if len(buf)<4')
s=s.replace('ctx,prefix,eb:=int(buf[0]),int(buf[1]),int(buf[2]);pos:=3','ctx,prefix,eb,shift:=int(buf[0]),int(buf[1]),int(buf[2]),int(buf[3]);pos:=4')
s=s.replace('prefix<0||prefix>2','prefix>2||shift>1')
o='''  var r uint32
  if s>0{
   l:=(s-1)/4+1;v:=(s-1)%4
   if l>8*w{return nil,ioTypeErr()}'''
n='''  var r uint32
  l:=s/4-shift*int(ex[i]);v:=s%4
  if l<0||l>8*w||l==0&&v!=0{return nil,ioTypeErr()}
  if l>0{'''
assert s.count(o)==1
s=s.replace(o,n,1)
o='''for _,c:=range [][2]int{{1,2},{4,0},{4,1},{4,2},{8,2},{16,2}}'''
n='''for _,c:=range [][3]int{{1,0,1},{1,1,1},{1,2,1},{4,0,1},{4,1,1},{4,2,1},{8,1,1},{8,2,1},{4,2,0},{16,2,0}}'''
assert o in s
s=s.replace(o,n,1).replace('pred,c[0],c[1])','pred,c[0],c[1],c[2])',1)
s=s.replace('arm=c%dp%d bytes=','arm=c%dp%ds%d bytes=').replace('n,c[0],c[1],len(z)','n,c[0],c[1],c[2],len(z)')
(p/'src'/'lr404_test.go').write_text(s)
