from pathlib import Path
p=Path("restart-native/zeros3.go")
s=p.read_text()
x="if folded++; folded == 8 {"
assert s.count(x)==1
s=s.replace(x,"""folded++
					jump := folded >= 32
					if folded == 1 || folded == 8 {
						it := view.base
						if it.ok {
							p := it.page
							n := len(p.restarts) / 4
							at := sort.Search(n, func(i int) bool { return p.restart(i) >= it.pos })
							if at+1 < n {
								first, err := p.restartKey(at+1)
								if err == nil && bytes.HasPrefix(first, []byte(lo)) && bytes.HasPrefix(first[len(bucket)+1:], cp) {
									jump = true
								}
							}
							if it.t != nil && it.pg+1 < it.t.pages() {
								first := it.t.firstKey(it.pg+1)
								if bytes.HasPrefix(first, []byte(lo)) && bytes.HasPrefix(first[len(bucket)+1:], cp) {
									jump = true
								}
							}
						}
					}
					if jump {""",1)
p.write_text(s)
