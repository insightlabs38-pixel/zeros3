from pathlib import Path
base=Path("ma879/pristine/zeros3.go").read_text()
s=Path("ma889/src/zeros3.go").read_text()
i=s.index("func repSNencodeCPPHash(");j=s.index("// Port source:",i);a=s[i:j]
a=a.replace("ma889CPPHash","repSNencodeCPPHashOwned").replace("ma889CPPReuse","repSNencodeCPPOwned").replace("ma889Scratch","repSNPredictScratch")
import re
a=re.sub(r"(?m)^var ma889Mode atomic.Int32\n","",a)
a=re.sub(r"(?m)^var ma889NoCopyCalls atomic.Int64\n","",a)
a=re.sub(r"(?m)^var repSNPredictScratchCalls atomic.Int64\n","",a)
a=re.sub(r"(?m)^\s*repSNPredictScratchCalls.Add\(1\)\n","\n",a)
a=a.replace("if ma889Mode.Load()&1 == 0 {","if scratch == nil {")
a=a.replace('''} else {
		ma889NoCopyCalls.Add(1)
	}''','''}''')
assert "ma889" not in a and "ScratchCalls" not in a and "buf := src" in a
i0=base.index("func repSNencodeCPPHash(");j0=base.index("// Port source:",i0)
s=base[:i0]+a+base[j0:]
i=s.index("func repSSEncode(");j=s.index("// Port source:",i);a=s[i:j]
start="var    "
old="lz4an := &hcLz4z3Analyzer"
assert a.count(old)==1
a=a.replace(old,"var fastCPP repSNPredictScratch\n "+old,1)
old="if f != nil && bytes.Equal(f(dec), rb.Payload) {"
assert a.count(old)==1
a=a.replace(old,'''if f == nil {continue}
 var guess []byte
 if p==repSSPredCPP || p==repSSPredCPP15 {
  top:=uint(14)
  if p==repSSPredCPP15 {top=15}
  guess=repSNencodeCPPOwned(dec,top,&fastCPP)
 }else{
  guess=f(dec)
 }
 if bytes.Equal(guess,rb.Payload) {''',1)
s=s[:i]+a+s[j:]
Path("ma892/source/zeros3.go").write_text(s)
