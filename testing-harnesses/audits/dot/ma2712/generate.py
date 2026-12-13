from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
a=src.index('func planWholeGroups('); b=src.index('\ntype wholeFarEnt struct',a)
old=src[a:b]
Path(sys.argv[3]).write_text('package main\n\nimport("container/heap";"math")\n\n'+old.replace('func planWholeGroups(', 'func ma2712StockPlan('))
new=old
def edit(a,b):
    global new
    assert new.count(a)==1, a
    new=new.replace(a,b)
edit('\n\tseqC := make([]uint32, 0, nrefs)','')
edit('seqC = append(seqC, ci)','p.seqR = append(p.seqR, int32(ci))')
edit('next := make([]int32, len(seqC))','next := make([]int32, len(p.seqR))')
edit('for _, c := range seqC {\n\t\tlast[c] = never','for _, c := range p.seqR {\n\t\tlast[uint32(c)] = never')
edit('for q := len(seqC) - 1; q >= 0; q-- {\n\t\tc := seqC[q]','for q := len(p.seqR) - 1; q >= 0; q-- {\n\t\tc := uint32(p.seqR[q])')
edit('for _, c := range seqC {\n\t\tkept[c] = -1','for _, c := range p.seqR {\n\t\tkept[uint32(c)] = -1')
edit('for q, c := range seqC {','// Until a slot is assigned its final read number, it holds the\n\t// digest index. All later slots are untouched during this pass.\n\tfor q, c0 := range p.seqR {\n\t\tc := uint32(c0)')
edit('p.seqR = append(p.seqR, r)','p.seqR[q] = r')
Path(sys.argv[2]).write_text(src[:a]+new+src[b:])
