from pathlib import Path
df=Path("df63/zeros3.go").read_text()
ms=Path("ma728/source/zeros3.go").read_text()
s0="var ma728Singleton bool"
e0="\n\tfor {"
a=ms.index(s0);b=ms.index(e0,a)
chunk=ms[a:b].replace("ma728Singleton","ma734Singleton")
old="func (v *nsView[V]) next() bool {"
assert df.count(old)==1
df=df.replace(old,chunk)
a="func nsCmpBS(b []byte, s string) int {"
b="\nfunc "
r=Path("ma726/source/zeros3.go").read_text()
def cmp(s):
 p=s.index(a)
 return s[p:s.index(b,p+len(a))]
c=cmp(r).replace("if n >= 24", "if ma734Word && n >= 24")
assert c!=cmp(r)
df=df.replace(cmp(df),"var ma734Word bool\n\n"+c)
Path("ma734/source/zeros3.go").write_text(df)
src=Path("ma728/source/ma728_test.go").read_text()
src=src.replace("MA728","MA734").replace("ma728Singleton","ma734Singleton")
src=src.replace("defer func() { ma734Singleton = false }()",'''apply:=func(arm int){ma734Singleton=arm&2!=0;ma734Word=arm&1!=0}
 defer apply(0)''')
src=src.replace("for _, alt := range []bool{false, true}","for alt:= range 4").replace("ma734Singleton = alt","apply(alt)").replace("ma734Singleton = fast","apply(fast)")
src=src.replace("for round := range 7","for round := range 9")
import re
src,n=re.subn(r'arms := \[\]bool\{false, true, false\}\s*if round%2 != 0 \{\s*arms = \[\]bool\{true, false, true\}\s*}\s*for slot, (alt|fast) := range arms \{',lambda m:f"for slot:= range 4 {{\n {m.group(1)}:=(round+slot)%4",src)
assert n==2,n
src=src.replace("fast=%t","arm=%d").replace("range 480","range 1200").replace("480*size","1200*size").replace("range 16", "range 32")
assert src.count(':= (round+slot)%4')==0 and src.count(':=(round+slot)%4')==2
Path("ma734/source/ma734_test.go").write_text(src)
