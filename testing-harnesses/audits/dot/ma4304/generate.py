import sys
from pathlib import Path
base,scoped,opaque,out=map(Path,sys.argv[1:])
seed,s,t=base.read_text(),scoped.read_text(),opaque.read_text()
def region(src,first,last):
    a=src.index(first); b=src.index(last,a)
    return a,b,src[a:b]
a,b,now=region(s,'type repPQdecoder struct','// repPQreplayTokens bounds')
_,_,old=region(seed,'type repPQdecoder struct','// repPQreplayTokens bounds')
_,_,view=region(t,'type repPQdecoder struct','// repPQreplayTokens bounds')
assert now==old and view!=old, 'independent parents unexpectedly overlap in decoder core'
s=s[:a]+view+s[b:]
_,_,getter=region(t,'// structuredOpaqueView returns','// The lab Bundle')
k=s.index('// The lab Bundle')
s=s[:k]+getter+s[k:]
a,b,f=region(s,'func repSCParquetRangeTo(', 'func repSCsstRecipe(')
needle='return repPQdecodeRange(w, rec, func(id repPQID) ([]byte, error) { return c.structuredGet(id) }, off, n, repStructuredParquetLimits())'
assert f.count(needle)==1
f=f.replace(needle,'return repPQdecodeRangeWithOpaque(w, rec, c.structuredGet, off, n, repStructuredParquetLimits(), c.structuredOpaqueView)')
out.write_text(s[:a]+f+s[b:])
