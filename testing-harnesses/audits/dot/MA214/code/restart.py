from pathlib import Path
p=Path("schemes/zeros3.go");s=p.read_text()
s=s.replace("var ma214Geometry bool","var ma214Geometry int",1)
s=s.replace("if ma214Geometry {","if ma214Geometry != 0 {",1)
x="""							it := view.base
							if it.ok && it.t != nil && it.pg+1 < it.t.pages() {"""
assert s.count(x)==1
s=s.replace(x,"""							it := view.base
							if ma214Geometry == 2 && it.ok {
								page := it.page
								restarts := len(page.restarts) / 4
								at := sort.Search(restarts, func(i int) bool { return page.restart(i) >= it.pos })
								if at+1 < restarts {
									first, err := page.restartKey(at+1)
									if err == nil && bytes.HasPrefix(first, []byte(lo)) && bytes.HasPrefix(first[len(bucket)+1:], cp) {
										jump = true
									}
								}
							}
							if it.ok && it.t != nil && it.pg+1 < it.t.pages() {""")
p.write_text(s)
p=Path("schemes/lr140_test.go");s=p.read_text()
a=s.index("type mode struct")
b=s.index("var cursors",a)
s=s[:a]+'''type mode struct {threshold int;reuse bool; geom int}
	modes := []mode{{8,false,0},{8,true,0},{1,false,0},{8,false,1},{8,true,1},{8,false,2},{8,true,2}}
	'''+s[b:]
s=s.replace("geom=%v","geom=%d")
p.write_text(s)
