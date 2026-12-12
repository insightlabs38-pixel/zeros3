from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
# ma2401/generate.py installed the exact control and treatment in the same source.
a=s.index('var ma2401Local bool');b=s.index('// searchGroups',a)
s=s[:a]+'''// Snapshot only this partition's selections. Partition members are sorted
// and unique. The common contiguous case (including all-node placement)
// retains the original efficient bulk clone.
func snapshotSel(e *rgEval, part []int32) []int32 {
    if len(part)==0 {return nil}
    lo,hi:=int(part[0]),int(part[len(part)-1])
    if hi-lo==len(part)-1 {return slices.Clone(e.sel[lo:hi+1])}
    out:=make([]int32,len(part))
    for k,v:=range part {out[k]=e.sel[v]}
    return out
}

func restoreSel(e *rgEval, part []int32, sel []int32) {
    for k,v:=range part {e.set(v,sel[k])}
}

'''+s[b:]
old='if ma2401Local { g.searchB7(ev, part, start) } else {g.searchB7(ev, part, snapshotSel(e,part))}'
assert s.count(old)==1
s=s.replace(old,'g.searchB7(ev, part, start)')
assert s.count('ma2401Selection(saved, k, v)')==2
s=s.replace('ma2401Selection(saved, k, v)','saved[k]')
a=s.index('func (g *rgGraph) solve(')
b=s.index('// partSig',a)
block=s[a:b]
old='\t\t\tfor _, v := range part {\n\t\t\t\te.set(v, saved[v])\n\t\t\t}'
assert block.count(old)==1
block=block.replace(old,'\t\t\trestoreSel(e, part, saved)')
assert 'saved[v]' not in block
s=s[:a]+block+s[b:]
assert 'ma2401' not in s
p.write_text(s)
