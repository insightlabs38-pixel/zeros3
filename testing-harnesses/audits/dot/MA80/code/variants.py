#!/usr/bin/env python3
from pathlib import Path
import argparse,re
p=argparse.ArgumentParser()
p.add_argument("stock",type=Path)
p.add_argument("output",type=Path)
p.add_argument("--select",default="")
a=p.parse_args()
src=a.stock.read_text(); root=a.output; root.mkdir(parents=True,exist_ok=True)
def decl(name):
    start=src.index("func "+name+"(")
    end=src.index("\n}\n",start)+3
    return src[start:end]
def replace1(s,k,v):
    assert s.count(k)==1,(k,s.count(k))
    return s.replace(k,v)
aligned='''// takeAligned returns already byte-aligned input without moving its logical cursor on refusal.
func hcBrotliz3_takeAligned(r *hcBrotliz3_bitReader, n int) ([]byte, bool) {
    if r.bad || r.nacc&7 != 0 { return nil,false }
    start:=r.pos-int(r.nacc>>3)
    if n<0 || n>len(r.b)-start {return nil,false}
    r.acc,r.nacc,r.pos=0,0,start+n
    return r.b[start:r.pos],true
}
'''
expand='''// appendMatch implements Brotli's forward, potentially self-overlapping match.
func hcBrotliz3_appendMatch(out []byte, dist,n int) []byte {
    if n <= 16 {
        for i:=0;i<n;i++ {out=append(out,out[len(out)-dist])}
        return out
    }
    start:=len(out)
    out=slices.Grow(out,n)
    out=out[:start+n]
    done:=copy(out[start:],out[start-dist:start])
    for done<n {done+=copy(out[start+done:],out[start:start+done])}
    return out
}
'''
fixed=replace1(decl("hcBrotliz3_readHuff"),"lens := make([]uint8, n)","var lengths [704]uint8 // the command alphabet is the largest caller\n\tlens := lengths[:n]")
dec=decl("hcBrotliz3_decode")
def apply(d, features):
    if "trace" in features:
        for s in ["tr.LgWin = int(wbits)","tr.EmptyLast = true","tr.Markers = append(tr.Markers, len(out))",
                  "tr.Blocks = append(tr.Blocks, hcBrotliz3TraceBlock{bstart, len(out), true, false})",
                  "tr.Blocks = append(tr.Blocks, hcBrotliz3TraceBlock{bstart, len(out), false, last})"]:
            d=replace1(d,s,"if tr != nil { "+s+" }")
    if "bulk" in features:
        raw='''for i := 0; i < mlen && !r.bad; i++ {
				out = append(out, byte(r.bits(8)))
			}'''
        d=replace1(d,raw,"if b,ok:=hcBrotliz3_takeAligned(r,mlen);ok { out=append(out,b...) } else {"+raw+"}")
        raw='''for ; n > 0 && !r.bad; n-- {
				r.bits(8)
			}'''
        d=replace1(d,raw,"if _,ok:=hcBrotliz3_takeAligned(r,n);!ok {"+raw+"}")
    if "expand" in features or "expandguard" in features:
        scalar='''for i := 0; i < cp; i++ {
					out = append(out, out[len(out)-dist])
				}'''
        text="out = hcBrotliz3_appendMatch(out,dist,cp)"
        if "expandguard" in features:
            text="if cp >= 64 {"+text+"} else {"+scalar+"}"
        d=replace1(d,scalar,text)
    if "size" in features:
        d=replace1(d,"end := len(out) + mlen","out = slices.Grow(out, min(mlen, 64<<10))\n\t\tend := len(out) + mlen")
    if "small" in features:
        d=replace1(d,"end := len(out) + mlen", "if len(out) == 0 && mlen <= 64<<10 { out = slices.Grow(out,mlen) }\n\t\tend := len(out) + mlen")
    if "tree" in features:
        for name,n in [('lt','ntl'),('it','bi.n'),('dt','ntd')]:
            k=f"{name} := make([]hcBrotliz3_huff, {n})"
            d=replace1(d,k,f"var {name}local [1]hcBrotliz3_huff\n\t\t{name} := {name}local[:]\n\t\tif {n} != 1 {{ {k.replace(':=','=')} }}")
    return d
features=["trace","bulk","expand","size","tree","lens","small","expandguard"]
def helpers(fs):
    return ("\n"+aligned if "bulk" in fs else "")+("\n"+expand if "expand" in fs or "expandguard" in fs else "")
if a.select:
    fs=a.select.split(",")
    assert set(fs).issubset(features)
    best=replace1(src,dec,helpers(fs)+apply(dec,fs))
    if "trace" in fs:
        best=replace1(best,decl("hcBrotliz3Decode"),'''func hcBrotliz3Decode(src []byte, maxOut int) ([]byte, error) {
    return hcBrotliz3_decode(src,maxOut,nil)
}
''')
    if "lens" in fs:
        best=replace1(best,decl("hcBrotliz3_readHuff"),fixed)
    (root/"selected.go").write_text(best)
else:
    banks=['package main\nimport "slices"\n',helpers(features),fixed.replace("hcBrotliz3_readHuff(","ma80FixedHuff(",1)]
    for name,flags in [("stock",[]),*[(f,[f]) for f in features],("combined",features[:6]),("release",["trace","bulk","expandguard","small","lens"]),("compact",["trace","bulk","expand","lens"])]:
        d=apply(dec,flags).replace("hcBrotliz3_decode(","ma80_"+name+"(",1)
        if "lens" in flags:
            d=d.replace("hcBrotliz3_readHuff(","ma80FixedHuff(")
        banks.append(d)
    (root/"variants_test.go").write_text("\n".join(banks))
