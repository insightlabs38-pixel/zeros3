from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) verifyWholeObjects(');b=s.index('\n}\n',a)+3
v=s[a:b]
def edit(s,x,y):
 assert s.count(x)==1,x
 return s.replace(x,y)
v=edit(v,'found := make([][]VerifyIssue, len(uuids))','found := newWholeIssuePages(len(uuids))')
v=edit(v,'const blk = 1024','const blk = wholeIssuePageSize')
v=edit(v,'''parts[b] = s.wholeCollect(rr, bad, uuids[k], k, &refBuf, &found[k], parts[b])''','''var issues []VerifyIssue
			parts[b] = s.wholeCollect(rr, bad, uuids[k], k, &refBuf, &issues, parts[b])
			found.add(k, issues...)''')
v=edit(v,'''found[k] = append(found[k], VerifyIssue{Kind: kind, Subject: "manifest " + uuids[k], Detail: detail})''','''found.add(int(k), VerifyIssue{Kind: kind, Subject: "manifest " + uuids[k], Detail: detail})''')
v=edit(v,'''	for _, fs := range found {
		for _, iss := range fs {
			res.addIssue(iss.Kind, iss.Subject, iss.Detail)
		}
	}''','''	for i := range found.pages {
		page := found.pages[i].Load()
		if page == nil { continue }
		for _, fs := range *page {
			for _, iss := range fs {
				res.addIssue(iss.Kind, iss.Subject, iss.Detail)
			}
		}
	}''')
helper='''const wholeIssuePageSize = 1024

// wholeIssuePages keeps report order without reserving a slice header for
// each healthy root. The metadata workers own separate pages. The hashers
// can report different roots on the same page, so a page is published once
// by compare-and-swap before writing their independently owned slots.
type wholeIssuePage [][]VerifyIssue

type wholeIssuePages struct {
	n int
	pages []atomic.Pointer[wholeIssuePage]
}

func newWholeIssuePages(n int) wholeIssuePages {
	return wholeIssuePages{n:n,pages:make([]atomic.Pointer[wholeIssuePage],(n+wholeIssuePageSize-1)/wholeIssuePageSize)}
}

func (p wholeIssuePages) add(k int, issues ...VerifyIssue) {
	if len(issues)==0 {return}
	b, i := k/wholeIssuePageSize, k%wholeIssuePageSize
	cell := &p.pages[b]
	page := cell.Load()
	if page == nil {
		candidate := make(wholeIssuePage, min(wholeIssuePageSize, p.n-b*wholeIssuePageSize))
		if cell.CompareAndSwap(nil, &candidate) {
			page = &candidate
		} else {
			page = cell.Load() // no deletion, the winner always remains visible
		}
	}
	(*page)[i] = append((*page)[i], issues...)
}

'''
comment=s.index('// verifyWholeObjects feeds')
assert comment<a
s=s[:comment]+helper+s[comment:a]+v+s[b:]
Path(sys.argv[2]).write_text(s)
