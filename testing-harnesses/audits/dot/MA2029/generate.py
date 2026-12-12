from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func dwDcoreBuildIndexInto(');j=s.index('func (x *dwDcoreIndex) sampled',i)
out=s[i:j].replace('func dwDcoreBuildIndexInto(', 'func ma2029BuildIndexInto(').replace('recycle *[]uint64)', 'recycle *[]uint64,mode int)')
out=out.replace('x.indexBase(bi, b)','''switch mode{
 case 1: if x.nbits==0{x.ma2029Dense(bi,b)}else{x.indexBase(bi,b)}
 case 2: x.ma2029Unrolled(bi,b)
 }''')
i=s.index('func (x *dwDcoreIndex) indexBase(');j=s.index('// insertMixed inserts',i)
base=s[i:j]
out+=base.replace(') indexBase(',') ma2029Dense(').replace('if x.sampled(h) {','{')
tail=base.replace(') indexBase(bi int, b []byte)',') ma2029Tail(bi int, b []byte, start int)').replace('vs := x.starts[bi]','vs := x.starts[bi]+int64(start)')
out+=tail
out+="""
func(x *dwDcoreIndex)ma2029Unrolled(bi int,b []byte){
 const stripe=128
 w:=x.p.Window;end:=len(b)-w+1
 var mixed [4][stripe]uint64
 var offsets [4][stripe]int64
 start:=0
 for ;start+4*stripe<end;start+=4*stripe{
"""
out+="\n".join(f"a{i}:=start+{i}*stripe;h{i}:=x.hash0(b[a{i}:]);n{i}:=0" for i in range(4))
out+="\nfor j:=0;j<stripe;j++{\n"
for i in range(4):
 out+=f"""if x.sampled(h{i}){{mixed[{i}][n{i}]=dwDcore_mix64(h{i});offsets[{i}][n{i}]=x.starts[bi]+int64(a{i}+j);n{i}++}}
 h{i}=dwDcore_rollNext(h{i},b[a{i}+j],b[a{i}+j+w],w)
 """
out+='}\n'
out+="\n".join(f"x.insertMixed(mixed[{i}][:n{i}],offsets[{i}][:n{i}])" for i in range(4))
out+='}\nif start<end{x.ma2029Tail(bi,b[start:],start)}\n}\n'
Path(sys.argv[2]).write_text('package main\n'+out)
