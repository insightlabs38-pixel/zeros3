from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('\t\tvar win []wholeMember',s.index('func (s *Store) verifyWholeObjects'));b=s.index('\n\t}\n\tfor _, fs := range found',a)
old=s[a:b]
assert 'if refs >= wholePlanRefs' in old
new='''		for start := 0; start < len(groups); {
			end := wholeGroupWindowEnd(ms, groups, start, wholePlanRefs)
			var win []wholeMember
			wg := make([][]int32, 0, end-start)
			for _, g := range groups[start:end] {
				local := make([]int32, len(g))
				for i, j := range g {
					local[i] = int32(len(win))
					win = append(win, ms[j])
				}
				wg = append(wg, local)
			}
			p := planWholeGroups(rr.tbl, win, wg, budget, scratch)
			s.runWhole(rr.tbl, win, p, workers, func(j int, kind, detail string) {
				k := win[j].k
				found[k] = append(found[k], VerifyIssue{Kind: kind, Subject: "manifest " + uuids[k], Detail: detail})
			})
			start = end
		}'''
s=s[:a]+new+s[b:]
i=s.index('// wholeCollect appends')
s=s[:i]+'''// wholeGroupWindowEnd admits complete groups prospectively. A group
// larger than the limit still runs, but alone, with no smaller neighbors.
func wholeGroupWindowEnd(ms []wholeMember, groups [][]int32, start, limit int) int {
	end, refs := start, 0
	for ; end < len(groups); end++ {
		n := 0
		for _, j := range groups[end] {
			n += len(ms[j].refs)
		}
		if end > start && n > limit-refs {
			break
		}
		refs += n
		if refs >= limit {
			end++
			break
		}
	}
	return end
}

'''+s[i:]
Path(sys.argv[2]).write_text(s)
