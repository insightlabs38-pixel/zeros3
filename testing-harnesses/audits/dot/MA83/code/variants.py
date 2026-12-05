#!/usr/bin/env python3
from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
modes=set(sys.argv[3].split(",")) if len(sys.argv)>3 else set()
def replace(s,k,v):
 assert s.count(k)==1,(s.count(k),k)
 return s.replace(k,v)
def edit(k,v):
 global src
 src=replace(src,k,v)
def region(mark,fn):
 global src
 i=src.index(mark)
 j=src.index("\n}\n",i)+3
 src=src[:i]+fn(src[i:j])+src[j:]
if "price" in modes or "emit" in modes:
 # Reconstructable candidate search, with no materialized alternative byte slices.
 helper=r'''
func hcLz4z3_varPrice(v int) int {return (bits.Len64(uint64(v)|1)+6)/7}
func (r hcLz4z3Recipe) wirePrice() int {
 n:=1
 switch r.Kind {
 case hcLz4z3KindPredicted:
  return n+1+hcLz4z3_varPrice(r.Accel)
 case hcLz4z3KindHybrid:
  n+=1+hcLz4z3_varPrice(r.Accel)+hcLz4z3_varPrice(r.Prefix)
 }
 n+=hcLz4z3_varPrice(len(r.Seqs))
 for i,s:=range r.Seqs{
  n+=hcLz4z3_varPrice(s.Lit)
  if s.Match!=0||i+1!=len(r.Seqs) {n+=hcLz4z3_varPrice(s.Match-hcLz4z3_minMatch)+hcLz4z3_varPrice(s.Off)}
 }
 return n
}
func (la *hcLz4z3_linkAnalysis) chooseBlock(i int,r hcLz4z3_linkRec)(best hcLz4z3Recipe,cost int,ok bool){
 c:=la.c[i]
 if r.seqs==nil && !r.exact[i] {return best,0,false}
 if r.seqs!=nil {
  best=hcLz4z3Recipe{Kind:hcLz4z3KindExplicit,Seqs:r.seqs}
  cost=best.wirePrice()
 }
 var alt hcLz4z3Recipe
 switch {
 case r.exact[i]:
  alt=hcLz4z3Recipe{Kind:hcLz4z3KindPredicted,Pred:c.pred,Accel:c.accel}
 case r.k[i]>0:
  k:=r.k[i]
  alt=hcLz4z3Recipe{Kind:hcLz4z3KindHybrid,Pred:c.pred,Accel:c.accel,Prefix:k,Seqs:r.seqs[k:]}
 default:
  return best,cost,true
 }
 if n:=alt.wirePrice();cost==0||n<cost {best,cost=alt,n}
 return best,cost,true
}
'''
 def emit(s):
  if "price" not in modes:
   h=helper[:helper.index("func (la *hcLz4z3_linkAnalysis) chooseBlock")]
   s=replace(s,"if len(h.Marshal()) < len(rc.Marshal()) {","if h.wirePrice() < rc.wirePrice() {")
   s=replace(s,"out = append(out, rc.Marshal()...)","out=rc.appendTo(out)")
   return h+s
  i=s.index("\tvar out []byte")
  return helper+s[:i]+r'''	if len(la.recs)==0 { return nil }
	framePrice:=func(i int)(int,bool){
		n:=0
		for _,r:=range la.recs{
			n+=1+hcLz4z3_varPrice(r.n)+len(r.ext)
			if r.tag&1==0{
				_,cost,ok:=la.chooseBlock(i,r)
				if !ok{return 0,false}
				n+=cost
			}
		}
		return n,true
	}
	best,valid:=framePrice(m)
	for i:=range la.c{
		if i==m{continue}
		if n,ok:=framePrice(i);ok&&(!valid||n<best) {m,best,valid=i,n,true}
	}
	out:=make([]byte,0,best)
	for _,r:=range la.recs {
		out=append(out,r.tag)
		out=binary.AppendUvarint(out,uint64(r.n))
		if r.tag&1==0 {
			rc,_,_:=la.chooseBlock(m,r)
			st.count(rc,len(r.seqs))
			out=rc.appendTo(out)
		}
		out=append(out,r.ext...)
	}
	return out
}
'''
 region("func (la *hcLz4z3_linkAnalysis) emit(",emit)
 def marshal(s):
  s=replace(s,"func (r hcLz4z3Recipe) Marshal() []byte {\n\tb := []byte{byte(r.Kind)}",
  "func (r hcLz4z3Recipe) Marshal() []byte { return r.appendTo(nil) }\nfunc (r hcLz4z3Recipe) appendTo(b []byte) []byte {\n\tb = append(b,byte(r.Kind))")
  return s
 region("func (r hcLz4z3Recipe) Marshal(",marshal)
if "cold" in modes:
 def lz4dict(s):
  return replace(s,"case repPQCodecLZ4Raw:\n\t\tif err := hcBrotliEnsureDict(); err != nil {\n\t\t\treturn nil, rec, err\n\t\t}\n\t\tbody, seqs","case repPQCodecLZ4Raw:\n\t\tbody, seqs")
 region("func (c *repPQCompressor) Analyze(",lz4dict)
Path(sys.argv[2]).write_text(src)
