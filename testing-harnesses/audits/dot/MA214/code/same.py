from pathlib import Path
p=Path("same/zeros3.go");s=p.read_text()
x="""func (it *nsTableIter) seek(from string) {
	t := it.t
	*it = nsTableIter{t: t, key: it.key[:0]}
	if t == nil || t.pages() == 0 {
		return
	}
	it.pg = t.pageFor(from)
	if !it.load() {
		return
	}"""
assert s.count(x)==1
s=s.replace(x,"""var ma214Parsed bool

func (it *nsTableIter) seek(from string) {
	t := it.t
	if t == nil || t.pages() == 0 {
		*it = nsTableIter{t: t, key: it.key[:0]}
		return
	}
	pg := t.pageFor(from)
	if ma214Parsed && it.ok && it.err == nil && it.pg == pg {
		it.pos, it.key, it.payload = 0, it.key[:0], nil
	} else {
		*it = nsTableIter{t: t, key: it.key[:0], pg: pg}
		if !it.load() {
			return
		}
	}""",1)
p.write_text(s)
p=Path("same/lr140_test.go");s=p.read_text()
a=s.index("type mode struct")
b=s.index("var cursors",a)
s=s[:a]+'''type mode struct {threshold int;reuse bool; geom int; parsed bool}
	modes := []mode{{8,false,0,false},{8,true,0,false},{8,true,0,true},{8,true,2,false},{8,true,2,true}}
	'''+s[b:]
s=s.replace("lr140Threshold, lr140Reuse, ma214Geometry = m.threshold, m.reuse, m.geom","lr140Threshold, lr140Reuse, ma214Geometry, ma214Parsed = m.threshold, m.reuse, m.geom, m.parsed")
s=s.replace("geom=%d rep=","geom=%d parsed=%v rep=").replace("m.reuse, m.geom, rep,","m.reuse, m.geom, m.parsed, rep,")
p.write_text(s)
