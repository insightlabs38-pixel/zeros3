from pathlib import Path
p=Path('work/zeros3.go')
s=p.read_text()
a=s.index('func buildLocIndexF')
b=s.index('func mergeLocIndex',a)
f=s[a:b]
f=f.replace('func buildLocIndexF','var ma189Mode = 0\n\nfunc buildLocIndexF',1)
f=f.replace('groupLocRecs(recs, min(nb, locGroupBits))','''gb := min(nb, locGroupBits)
	if (ma189Mode == 2 || ma189Mode == 4 || ma189Mode == 6) && len(recs) >= 1<<17 {
		gb = min(nb, 14)
	}
	groupLocRecs(recs, gb)''',1)
f=f.replace('recs[w] = *r','''if (ma189Mode != 3 && ma189Mode != 6) || w != i {
			recs[w] = *r
		}''',1)
start=f.index('\tfor b := range 1 << nb')
end=f.index('\t// Every bucket',start)
baseline=f[start:end]
cycle='''	if ma189Mode == 5 || ma189Mode == 6 || ma189Mode == 7 {
		for b := range 1 << nb {
			for next[b] < end[b+1] {
				i := next[b]
				d := top(&recs[i])
				if d == b {
					next[b]++
					continue
				}
				cur := recs[i]
				for d != b {
					j := next[d]
					next[d]++
					cur, recs[j] = recs[j], cur
					d = top(&cur)
				}
				recs[i] = cur
				next[b]++
			}
		}
	} else {
'''+baseline+'''	}
'''
f=f[:start]+cycle+f[end:]
a2=f.index('		if g := recs[end[b]:end[b+1]];')
b2=f.index('\n\t}',a2)
f=f[:a2]+'''		g := recs[end[b]:end[b+1]]
		if len(g) <= 1 { return }
		if (ma189Mode == 1 || ma189Mode == 4 || ma189Mode == 6 || ma189Mode == 7) && len(g) <= 16 {
			for i := 1; i < len(g); i++ {
				if cmpLocRec(&g[i-1], &g[i]) <= 0 { continue }
				cur := g[i]
				j := i
				for ; j > 0 && cmpLocRec(&cur, &g[j-1]) < 0; j-- {
					g[j] = g[j-1]
				}
				g[j] = cur
			}
		} else {
			slices.SortFunc(g, func(a, b locRec) int { return cmpLocRec(&a, &b) })
		}'''+f[b2:]
s=s[:a]+f+s[b:]
p.write_text(s)
