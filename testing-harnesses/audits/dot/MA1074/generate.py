from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func hcLz4z3_extLen(');b=s.index('\n}\n',a)+3
q=s[a:b].replace('hcLz4z3_extLen(', 'ma1074ExtLen(',1)
o='''	for {
		if k >= len(b) {'''
n='''	for len(b)-k>=8 {
		x:=binary.LittleEndian.Uint64(b[k:])
		if x != ^uint64(0) {break}
		k+=8
		n+=8*255
		if n>1<<31-1 {return 0,0,hcLz4z3ErrLimit}
	}
'''+o
assert q.count(o)==1
q=q.replace(o,n,1)
a=s.index('func hcLz4z3BuildH(');b=s.index('\n}\n',a)+3
r=s[a:b].replace('hcLz4z3BuildH(hist, plain []byte, seqs []hcLz4z3Seq)', 'ma1074BuildH(hist, plain []byte, seqs []hcLz4z3Seq, mode int)',1)
o='''	out := make([]byte, 0, len(plain)/2+16)'''
n='''    capacity:=len(plain)/2+16
    if mode&1!=0 {
     literal:=0
     for _,s:=range seqs {
      if s.Lit<0||s.Lit>len(plain)-literal {literal=-1;break}
      literal+=s.Lit
     }
     if literal>=0&&len(seqs)<=len(plain) {
      capacity=literal+3*len(seqs)+len(plain)/255+16
     }
    }
	out := make([]byte, 0, capacity)
    emit:=hcLz4z3_appendExt
    if mode&2!=0 {emit=ma1074AppendExt}'''
assert r.count(o)==1
r=r.replace(o,n,1).replace('hcLz4z3_appendExt(out,','emit(out,')
a=s.index('func hcLz4z3DecodeH(');b=s.index('\n}\n',a)+3
d=s[a:b].replace('hcLz4z3DecodeH(', 'ma1074DecodeH(',1).replace('hcLz4z3_extLen(','ma1074ExtLen(')
helper='''var ma1074FF=func()(x [64]byte){for i:=range x{x[i]=255};return}()
func ma1074AppendExt(dst []byte,n int)[]byte {
 if n<255*8{return hcLz4z3_appendExt(dst,n)}
 k:=n/255
 for k>=len(ma1074FF){dst=append(dst,ma1074FF[:]...);k-=len(ma1074FF)}
 dst=append(dst,ma1074FF[:k]...)
 return append(dst,byte(n%255))
}
'''
(p/'src'/'ma1074_variants_test.go').write_text('package main\nimport ("bytes";"encoding/binary")\n'+q+'\n'+helper+'\n'+r+'\n'+d)
