#!/usr/bin/env python3
from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
output=Path(sys.argv[2])
h="func hcLz4z3_fastSeqs("
i=src.index(h);j=src.index("\n}\n",i)+3
baseline=src[i:j]
def edit(s,x,y):
 assert s.count(x)==1,(s.count(x),x)
 return s.replace(x,y)
def variant(s,modes):
 if "alias" in modes:
  a=s.index("\t// diverged reports")
  b=s.index("\tif n >=",a)
  s=s[:a]+s[b:]
  s=edit(s,'''				seqs = append(seqs, hcLz4z3Seq{Lit: lit, Match: ml + hcLz4z3_minMatch, Off: ip - match})
				if diverged() {
					return seqs[:len(seqs)-1], true
				}
''','''				next := hcLz4z3Seq{Lit:lit,Match:ml+hcLz4z3_minMatch,Off:ip-match}
				if target == nil {seqs=append(seqs,next)} else {
					k:=len(seqs)
					if k>=len(target)||target[k]!=next {return seqs,true}
					seqs=target[:k+1:k+1]
				}
''')
  s=edit(s,"return append(seqs, hcLz4z3Seq{Lit: n - anchor}), false",'''last:=hcLz4z3Seq{Lit:n-anchor}
	if target!=nil {
		k:=len(seqs)
		if k>=len(target)||target[k]!=last{return seqs,true}
		return target[:k+1:k+1],false
	}
	return append(seqs,last),false''')
 if "shape" in modes:
  s=edit(s,'''			for {
				ml := hcLz4z3_count''','''			for {
				if target!=nil {
					k:=len(seqs)
					if k>=len(target)||target[k].Match==0||target[k].Lit!=lit||target[k].Off!=ip-match{return seqs,true}
				}
				ml := hcLz4z3_count''')
 if "bound" in modes:
  s=edit(s,'''			for {
				h := forwardH''','''			// A four-byte seed strictly after the expected end cannot
			// yield the desired sequence, even after backward extension.
			lastSeed:=mflimitPlusOne
			if k:=len(seqs);k<len(target){
				q:=target[k]
				if q.Match>=hcLz4z3_minMatch&&q.Lit>=0&&q.Lit<=n-anchor&&q.Match<=n-anchor-q.Lit{
					lastSeed=min(lastSeed,anchor+q.Lit+q.Match-hcLz4z3_minMatch)
				}
			}
			for {
				if forwardIp>lastSeed{return seqs,true}
				h := forwardH''')
 if "special" in modes:
  assert {"bound","shape","alias"}.issubset(modes)
  # Separate compiler shapes avoid adding target-only branches to the replay loop.
  s=edit(s,"func hcLz4z3_fastSeqs(","func hcLz4z3_fastSeqsMode[M hcLz4z3_fastMode](")
  s=edit(s,"\tn := len(src)","\tvar mode M\n\tprobe := len(mode)==1\n\tn := len(src)")
  s=s.replace("target == nil","!probe").replace("target!=nil","probe")
  s=edit(s,"if k:=len(seqs);k<len(target){","if k:=len(seqs);probe && k<len(target){")
  s=edit(s,"if forwardIp>lastSeed{","if probe && forwardIp>lastSeed{")
  s="""type hcLz4z3_fastMode interface { ~[0]byte | ~[1]byte }
func hcLz4z3_fastSeqs(src []byte, accel int, u16,h4 bool,target []hcLz4z3Seq)([]hcLz4z3Seq,bool){
    if target==nil {return hcLz4z3_fastSeqsMode[[0]byte](src,accel,u16,h4,nil)}
    return hcLz4z3_fastSeqsMode[[1]byte](src,accel,u16,h4,target)
}
"""+s
 if "narrow" in modes:
  # A test-only invalid approximation: forbids the stock backward catch-up.
  s=edit(s,"anchor+q.Lit+q.Match-hcLz4z3_minMatch","anchor+q.Lit")

 return s
def instrument(s):
 s=edit(s,"target []hcLz4z3Seq)","target []hcLz4z3Seq, count *lr49Counter)")
 s=edit(s,"\t\t\t\th := forwardH","\t\t\t\tcount.probes++\n\t\t\t\th := forwardH")
 s=edit(s,"\t\t\t\tml := hcLz4z3_count","\t\t\t\tcount.extends++\n\t\t\t\tml := hcLz4z3_count")
 a=s.index("\n",s.index("ml := hcLz4z3_count"))
 s=s[:a]+"\n                count.matchBytes += ml"+s[a:]
 return s
if len(sys.argv)>3:
 output.write_text(src[:i]+variant(baseline,sys.argv[3].split(","))+src[j:])
else:
 names=[("stock",[]),("bound",["bound"]),("shape",["shape"]),("alias",["alias"]),("combined",["bound","shape","alias"]),("shapeAlias",["shape","alias"]),("unsafeNarrow",["bound","narrow"])]
 out=['package main\nimport "encoding/binary"\ntype lr49Counter struct {probes,extends,matchBytes int}\n']
 for name,modes in names:
  altered=variant(baseline,modes)
  out.append(altered.replace(h,"func lr49_"+name+"(",1))
  if name in ("stock","bound","combined"):
   out.append(instrument(altered).replace(h,"func lr49Count_"+name+"(",1))
 output.write_text("\n".join(out))
