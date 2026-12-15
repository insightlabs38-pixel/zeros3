from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
q='selected[i] = selectPruneVersions(snap[key], opt.KeepLast, cutoff)'
assert s.count(q)==1
s=s.replace(q,'selected[i] = ma3330Select(snap[key],opt.KeepLast,cutoff,ma3330Arm.Load())')
s+='''
var ma3330Arm atomic.Int32
func ma3330Select(rows []*historyVersionEntry,keep *int,cut *time.Time,mode int32)[]*historyVersionEntry {
    if mode==1 || mode==2 {
        if keep!=nil&&*keep>=len(rows){return nil}
        if mode==2&&cut==nil&&len(rows)>=32&&slices.IsSortedFunc(rows,func(a,b *historyVersionEntry)int{return cmp.Compare(a.seq,b.seq)}) {
            n:=len(rows)
            if keep!=nil {n-=*keep}
            return rows[:n:n]
        }
    }
    return selectPruneVersions(rows,keep,cut)
}
'''
b.write_text(s)
