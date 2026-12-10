from pathlib import Path
p=Path("ma730/source/zeros3.go")
baseline=p.read_text()
cand=Path("ma725/source/zeros3.go").read_text()
a=cand.index('// collectHistory lists')
b=cand.index('// nsFailed records',a)
part=cand[a:b]
assert 'if v.base.t == nil && len(v.layers) == 1 {' in part
part=part.replace('if v.base.t == nil && len(v.layers) == 1 {','if ma730Mode != 0 && v.base.t == nil && len(v.layers) == 1 {')
s='''	if n > 0 {
			out = make([]historyNamespaceObject, 0, n)
		}
'''
assert s in part
part=part.replace(s,s+'''		if ma730Mode == 2 {
			for it.valid() {
				row := it.cur()
				it.next()
				if v.dead(row.v) {
					continue
				}
				bucket, key, _ := strings.Cut(row.k, "\\x00")
				for _, e := range row.v {
					out = append(out, historyNamespaceObject{bucket: bucket, key: key, entry: e})
				}
			}
			return out, s.nsFailed(v.err)
		}
''')
a=baseline.index('// collectHistory lists')
b=baseline.index('// nsFailed records',a)
p.write_text(baseline[:a]+"var ma730Mode int\n\n"+part+baseline[b:])
