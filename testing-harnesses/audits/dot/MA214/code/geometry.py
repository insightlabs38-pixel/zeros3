from pathlib import Path
p=Path("work/zeros3.go")
s=p.read_text()
assert s.count("var lr140Threshold = 8")==1
s=s.replace("var lr140Threshold = 8","var lr140Threshold = 8\nvar ma214Geometry bool")
x="if folded++; folded == lr140Threshold {"
assert s.count(x)==1
s=s.replace(x,"""folded++
					jump := folded == lr140Threshold
					if ma214Geometry {
						jump = folded >= 32
						if folded == 1 || folded == 8 {
							it := view.base
							if it.ok && it.t != nil && it.pg+1 < it.t.pages() {
								first := it.t.firstKey(it.pg+1)
								if bytes.HasPrefix(first, []byte(lo)) && bytes.HasPrefix(first[len(bucket)+1:], cp) {
									jump = true
								}
							}
						}
					}
					if jump {""")
p.write_text(s)
p=Path("work/lr140_test.go")
s=p.read_text().replace("func TestLR140Listing","func TestMA214Listing")
s=s.replace('reuse     bool','reuse     bool\n\t\tgeom bool').replace('reuse     bool\n\t\tgeom bool','reuse     bool\n\t\tgeom bool')
s=s.replace('reuse     bool','reuse     bool') # actual field spacing verified below
a=s.index("type mode struct")
b=s.index("var cursors",a)
s=s[:a]+'''type mode struct {threshold int;reuse,geom bool}
	modes := []mode{{8,false,false},{8,true,false},{1,false,false},{8,false,true},{8,true,true}}
	'''+s[b:]
s=s.replace("lr140Threshold, lr140Reuse = m.threshold, m.reuse","lr140Threshold, lr140Reuse, ma214Geometry = m.threshold, m.reuse, m.geom")
s=s.replace("reuse=%v rep=", "reuse=%v geom=%v rep=")
s=s.replace("size, m.threshold, m.reuse, rep,", "size, m.threshold, m.reuse, m.geom, rep,")
p.write_text(s)
