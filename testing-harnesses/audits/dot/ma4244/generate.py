from pathlib import Path
import sys
src,output,control=map(Path,sys.argv[1:])
s=src.read_text()
k=s.index("func (r *repPQrrd) explicit(")
end=s.index("\n}",k)+2
explicit=s[k:end]
needle="p := r.take((np*uint64(bw) + 7) / 8)"
assert explicit.count(needle)==1
candidate=explicit.replace(needle,needle+'''
    // Bound speculative growth even when the packed extent is present.
    if r.err == nil && np > 1 && np <= 4096 {
        pad = make([]uint32, 0, int(np))
    }
''')
i=s.index("func repPQparseRecipeMembers(")
seal="\n\treturn out, nil\n}"
j=s.index(seal,i)+len(seal)
old=s[i:j].replace("repPQparseRecipeMembers(","ma4244StockSplit(",1).replace("r.explicit(","r.ma4244StockExplicit(")
control.write_text("package main\nimport (\"math\"; \"math/bits\")\n"+explicit.replace(" explicit("," ma4244StockExplicit(",1)+"\n"+old+"\n")
output.write_text(s[:k]+candidate+s[end:])
