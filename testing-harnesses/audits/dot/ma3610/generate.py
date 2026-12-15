from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
p='func selectPruneVersions(entries []*historyVersionEntry, keepLast *int, cutoff *time.Time) []*historyVersionEntry {'
assert s.count(p)==1
s=s.replace(p,'''var ma3610BorrowSelection bool

'''+p+'''
	if ma3610BorrowSelection && slices.IsSortedFunc(entries,func(a,b *historyVersionEntry)int {return cmp.Compare(a.seq,b.seq)}) {
		n:=len(entries)
		if keepLast!=nil {n=max(0,n-*keepLast)}
		if n==0 {return nil}
		head:=entries[:n:n]
		if cutoff==nil {return head}
		firstGap:=n
		count:=0
		for i,e:=range head{
			if e.archivedAt.Before(*cutoff){count++}else if firstGap==n{firstGap=i}
		}
		if count==0{return nil}
		// A common archive-order cutoff selects a prefix. For
		// a wall-clock step backwards, preserve later matches.
		if count==firstGap {return head[:count:count]}
		out:=make([]*historyVersionEntry,firstGap,count)
		copy(out,head[:firstGap])
		for _,e:=range head[firstGap+1:]{
			if e.archivedAt.Before(*cutoff){out=append(out,e)}
		}
		return out
	}
''',1)
b.write_text(s)
