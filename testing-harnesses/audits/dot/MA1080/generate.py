from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
hooks=[
('''		for i := 0; i < n; i++ {
			for j := 0; j < w; j++ {
				out[j*n+i] = pc.vals.buf[i*w+j]
			}
		}''','out','pc.vals.buf','n','true'),
('''		for i := 0; i < pc.present; i++ {
			for j := 0; j < w; j++ {
				pc.vals.buf[i*w+j] = values[j*pc.present+i]
			}
		}''','pc.vals.buf','values','pc.present','false')]
for o,dst,src,n,enc in hooks:
 assert s.count(o)==1
 s=s.replace(o,f'\t\tif !ma1080Transpose({dst},{src},{n},w,{enc}) {{\n'+o+'\n\t\t}',1)
o='''		payload = append(append(make([]byte, 0, len(levels)+len(v)), levels...), v...)'''
assert s.count(o)==1
s=s.replace(o,'''
        if ma1080Mode.Load()&4!=0 {
           n:=len(levels)+len(v)
           if int64(n)!=int64(pg.Comp){return nil,repPQrecipeErr("page payload is %d bytes, its header says %d",n,pg.Comp)}
           b:=make([]byte,0,len(s.Hdr)+n)
           return append(append(append(b,s.Hdr...),levels...),v...),nil
        }
'''+o,1)
q='''func ma1080Transpose(dst,src []byte,n,w int,enc bool) bool {
 mode:=ma1080Mode.Load()
 if n<16||w<1||n>len(src)/w||n>len(dst)/w{return false}
 if mode&1!=0{
  switch w{
'''
for w in (2,4,8,12,16):
 q+=f'case {w}:\n'
 for enc in (True,False):
  q+=('if enc' if enc else 'else')+'{\n'
  lanes='dst' if enc else 'src'; rows='src' if enc else 'dst'
  for j in range(w): q+=f'p{j}:={lanes}[{j}*n:{j+1}*n]\n'
  q+=f'for i:=0;i<n;i++{{j:=i*{w};_={rows}[j+{w-1}]\n'
  for j in range(w):
   line=f'p{j}[i]',f'{rows}[j+{j}]'
   q+= '='.join(line if enc else line[::-1])+'\n'
  q+='}\n}'
 q+='\nreturn true\n'
q+='''  }
 }
 if mode&2!=0 {
  for base:=0;base<n;base+=64 {
   end:=min(n,base+64)
   for c:=0;c<w;c++{
    plane:=c*n
    if enc {for i:=base;i<end;i++{dst[plane+i]=src[i*w+c]}}else{
     for i:=base;i<end;i++{dst[i*w+c]=src[plane+i]}
    }
   }
  }
  return true
 }
 return false
}
'''
(p/'src'/'zeros3.go').write_text(s+'\n'+q)
