from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) verifyWholeObjects('); b=s.index('\n}\n',a)+3
v=s[a:b]
def edit(v,x,y):
 assert v.count(x)==1,x
 return v.replace(x,y)
v=edit(v,'found := make([][]VerifyIssue, len(uuids))','found := newWholeIssueSlots(len(uuids))')
v=edit(v,'const blk = 1024','const blk = wholeIssueSlotBlock')
v=edit(v,'parts[b] = s.wholeCollect(rr, bad, uuids[k], k, &refBuf, &found[k], parts[b])','''var issues []VerifyIssue
			parts[b] = s.wholeCollect(rr, bad, uuids[k], k, &refBuf, &issues, parts[b])
			if len(issues) != 0 { found.add(k, &issues[0]) }''')
v=edit(v,'''found[k] = append(found[k], VerifyIssue{Kind: kind, Subject: "manifest " + uuids[k], Detail: detail})''','''found.add(int(k), &VerifyIssue{Kind: kind, Subject: "manifest " + uuids[k], Detail: detail})''')
v=edit(v,'''	for _, fs := range found {
		for _, iss := range fs {
			res.addIssue(iss.Kind, iss.Subject, iss.Detail)
		}
	}''','''	for i := range found.pages {
		if p := found.pages[i].Load(); p != nil {
			for _, iss := range *p {
				if iss != nil { res.addIssue(iss.Kind, iss.Subject, iss.Detail) }
			}
		}
	}''')
helper='''const wholeIssueSlotBlock = 1024

// wholeIssueSlots keeps manifest order without an entry for each healthy
// manifest. Collection settles a manifest with at most one issue; only
// unsettled manifests join runWhole, which reports at most once per member.
// A concurrent hasher owns its slot, but can race to publish the page.
type wholeIssueSlotPage []*VerifyIssue

type wholeIssueSlots struct {
	n int
	pages []atomic.Pointer[wholeIssueSlotPage]
}

func newWholeIssueSlots(n int) wholeIssueSlots {
	return wholeIssueSlots{n:n,pages:make([]atomic.Pointer[wholeIssueSlotPage],(n+wholeIssueSlotBlock-1)/wholeIssueSlotBlock)}
}

func (p wholeIssueSlots) add(k int, issue *VerifyIssue) {
	page, slot := k/wholeIssueSlotBlock,k%wholeIssueSlotBlock
	cell := &p.pages[page]
	loaded := cell.Load()
	if loaded == nil {
		next := make(wholeIssueSlotPage, min(wholeIssueSlotBlock,p.n-page*wholeIssueSlotBlock))
		if cell.CompareAndSwap(nil, &next) { loaded = &next } else { loaded = cell.Load() }
	}
	(*loaded)[slot] = issue
}

'''
comment=s.index('// verifyWholeObjects feeds')
s=s[:comment]+helper+s[comment:a]+v+s[b:]
s=s.replace('// pass must hash it, or records in *found what metadata alone settles.', '// pass must hash it, or records at most one issue in *found when\n// metadata alone settles it.')
Path(sys.argv[2]).write_text(s)
