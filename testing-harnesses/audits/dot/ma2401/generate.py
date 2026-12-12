from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('func (g *rgGraph) solve(');j=s.index('// canonIn',i);a=s[i:j]
old='saved := slices.Clone(e.sel)'
assert a.count(old)==1
a=a.replace(old,'saved := snapshotSel(e, part)')
i2=a.index('func (g *rgGraph) searchB7(')
b=a[i2:]
assert b.count('saved[v]')==2
b=b.replace('for _, v := range part {\n\t\te.set(v, saved[v])','for k, v := range part {\n\t\te.set(v, ma2401Selection(saved, k, v))')
b=b.replace('for k, v := range part {\n\t\t\tselB[k] = e.sel[v]\n\t\t\te.set(v, saved[v])','for k, v := range part {\n\t\t\tselB[k] = e.sel[v]\n\t\t\te.set(v, ma2401Selection(saved, k, v))')
assert 'saved[v]' not in b
s=s[:i]+a[:i2]+b+s[j:]
old='g.searchB7(ev, part, slices.Clone(e.sel))'
assert s.count(old)==1
s=s.replace(old,'''if ma2401Local { g.searchB7(ev, part, start) } else {g.searchB7(ev, part, snapshotSel(e,part))}''')
i=s.index('func snapshotSel(');j=s.index('// searchGroups',i)
s=s[:i]+'''var ma2401Local bool
var ma2401SnapshotSlots uint64

func snapshotSel(e *rgEval, part []int32) []int32 {
    if !ma2401Local {
        ma2401SnapshotSlots+=uint64(len(e.sel))
        return slices.Clone(e.sel)
    }
    ma2401SnapshotSlots+=uint64(len(part))
    out:=make([]int32,len(part))
    for k,v:=range part {out[k]=e.sel[v]}
    return out
}

func ma2401Selection(sel []int32, k int, v int32) int32 {
    if ma2401Local {return sel[k]}
    return sel[v]
}

func restoreSel(e *rgEval, part []int32, sel []int32) {
    for k,v:=range part {e.set(v,ma2401Selection(sel,k,v))}
}

'''+s[j:]
p.write_text(s)
