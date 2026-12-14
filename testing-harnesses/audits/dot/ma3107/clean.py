from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (s *Store) rootGroupCut(')
j=s.index('\n}\n',i)+3
old=s[i:j]
assert 'for j := i;' in old and 'b += len(rec.data)' in old
new='''func (s *Store) rootGroupCut(q []*rootCommitReq) int {
	if len(q) <= 1 || txnGroupMaxBytes <= 0 || !s.txnOn() {
		return len(q)
	}
    // Nothing can cut until a new submission follows positive data.
    i,total:=0,0
    for ;i<len(q);i++{
        r:=q[i]
        if i>0 && r.lead!=nil && total>0{break}
        for _,rec:=range r.seg{total+=len(rec.data)}
    }
    // Keep the entire first-over-budget submission in the pending queue.
    start:=i
    for ;i<len(q);i++{
        r:=q[i]
        if r.lead!=nil{start=i}
        for _,rec:=range r.seg{total+=len(rec.data)}
        if total>txnGroupMaxBytes{return start}
    }
    return len(q)
}
'''
Path(sys.argv[2]).write_text(s[:i]+new+s[j:])
