from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
q='''		selected[i] = selectPruneVersions(snap[key], opt.KeepLast, cutoff)'''
assert s.count(q)==1
s=s.replace(q,'''		selected[i] = ma3323Select(snap[key], opt.KeepLast, cutoff, int(ma3323Arm.Load()))''')
s+='''
var ma3323Arm atomic.Int32

// The only production call is the synchronous plan builder, which reads
// returned elements and never changes the borrowed namespace history.
func ma3323Select(rows []*historyVersionEntry,keep *int,cutoff *time.Time,arm int)[]*historyVersionEntry {
    if arm!=1 && arm!=2 || cutoff!=nil && arm==1 ||
       !slices.IsSortedFunc(rows,func(a,b *historyVersionEntry)int{return cmp.Compare(a.seq,b.seq)}) {
        return selectPruneVersions(rows,keep,cutoff)
    }
    n:=len(rows)
    if keep!=nil {n=max(0,n-*keep)}
    rows=rows[:n:n]
    if n==0 {return nil}
    if cutoff==nil {return rows}
    var out []*historyVersionEntry
    start,end:=0,0
    for i,r:=range rows {
        if !r.archivedAt.Before(*cutoff) {continue}
        if out!=nil {out=append(out,r);continue}
        if start==end {start,end=i,i+1;continue}
        if i==end {end++;continue}
        // A second eligible run needs an owned slice, but the common
        // single-run or no-hit input never allocates.
        out=append(make([]*historyVersionEntry,0,end-start+1),rows[start:end]...)
        out=append(out,r)
    }
    if out!=nil {return out}
    if start==end {return nil}
    return rows[start:end:end]
}
'''
b.write_text(s)
