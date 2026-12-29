import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
needle='kind != 0 && kind != 1 && kind != 5'
assert s.count(needle)==1
s=s.replace(needle,'kind != 0 && kind != 1 && kind != 2 && kind != 5')
# Scope replacement to the existing ORC function only.
a=s.index('func ReadORCPhysicalDirectory(');b=s.index('// ---- protocol buffers',a)
part=s[a:b]
needle='''				} else {
					q, e := pqUnzstdCheck(p, int(block), nil, true)'''
assert part.count(needle)==1
part=part.replace(needle,'''				} else if kind == 2 {
					want, n := tcVarint(p)
					if n <= 0 || want > block {
						return nil, fmt.Errorf("ORC Snappy decoded block bound")
					}
					q, e := pqUnsnappy(p, int(want), nil)
					if e != nil || len(q) != int(want) {
						return nil, cmp.Or(e, fmt.Errorf("ORC Snappy decoded length"))
					}
					p = q
				} else {
					q, e := pqUnzstdCheck(p, int(block), nil, true)''')
s=s[:a]+part+s[b:]
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
