#!/usr/bin/env python3
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
def one(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
# Retain the original allocating parser as the canonical control for full scans.
x="func repPQparseRecipeMembers(b []byte, members []repMember, split bool, lim repPQLimits) (*repPQRecipe, error) {"
one(x,x+"""
    return repPQparseRecipeMembersSelect(b,members,split,lim,false,0,0)
}
func repPQparseRecipeMembersSelect(b []byte,members []repMember,split bool,lim repPQLimits,scoped bool,low,high int64)(*repPQRecipe,error){
""")
# The skipper deliberately mirrors the parse-only checks of explicit.
x="func repPQParseRecipe(b []byte, lim repPQLimits) (*repPQRecipe, error) {"
i=s.index("// ParseRecipe decodes")
i=s.rfind("// Port source:",0,i)
s=s[:i]+'''// explicitFor parses the same bounded input even when the segment cannot
// contribute to a particular read. It only omits the output allocation.
func (r *repPQrrd) explicitFor(bw int,maxHdrs uint64,need bool)([]uint64,[]uint32) {
    if need {return r.explicit(bw,maxHdrs)}
    n:=r.uv(maxHdrs)
    if n>uint64(len(r.b)-r.pos) {
        r.fail("%d run headers in %d bytes",n,len(r.b)-r.pos)
        return nil,nil
    }
    for i:=uint64(0);i<n;i++{r.uv(1<<32-1)}
    np:=r.uv(1<<24)
    if bw==0 && np!=0 || np*uint64(bw)>uint64(len(r.b)-r.pos)*8 {
        r.fail("%d pad values of width %d",np,bw)
        return nil,nil
    }
    r.take((np*uint64(bw)+7)/8)
    return nil,nil
}

'''+s[i:]
one("s.Lay.LvlHdrs, s.Lay.LvlPad = r.explicit(bits.Len(uint(col.MaxDef)), 1<<22)",
    "s.Lay.LvlHdrs, s.Lay.LvlPad = r.explicitFor(bits.Len(uint(col.MaxDef)),1<<22,!scoped||off<high && off+s.Total>low)")
one("s.Lay.ValHdrs, s.Lay.ValPad = r.explicit(s.Lay.ValBW, 1<<22)",
    "s.Lay.ValHdrs, s.Lay.ValPad = r.explicitFor(s.Lay.ValBW,1<<22,!scoped||off<high && off+s.Total>low)")
x="func repSCparquetParsedRecipe(c *repCall) (*repPQRecipe, error) {"
one(x,x+"""
   return repSCparquetParsedSelect(c,false,0,0)
}
func repSCparquetParsedSelect(c *repCall,scoped bool,low,high int64)(*repPQRecipe,error){
""")
one("repPQparseRecipeMembers(c.Rep.Recipe, c.Rep.Members, true, repStructuredParquetLimits())",
    "repPQparseRecipeMembersSelect(c.Rep.Recipe,c.Rep.Members,true,repStructuredParquetLimits(),scoped,low,high)")
i=s.index("func repSCParquetRangeTo")
j=s.index("type repSCsstDecoder",i)
p=s[i:j]
k="rec, err := repSCparquetParsedRecipe(c)"
assert p.count(k)==1
s=s[:i]+p.replace(k,'''var rec *repPQRecipe
    var err error
    if off>=0 && n>0 && off<=c.Rep.Size && n<=c.Rep.Size-off && (off!=0||n!=c.Rep.Size){
        rec,err=repSCparquetParsedSelect(c,true,off,off+n)
    }else{
        rec,err=repSCparquetParsedRecipe(c)
    }''')+s[j:]
dst.write_text(s)
