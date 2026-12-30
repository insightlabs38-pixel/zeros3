import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
needle='kind != 0 && kind != 1 && kind != 5'
assert s.count(needle)==1
s=s.replace(needle,'kind != 0 && kind != 1 && kind != 2 && kind != 5')
a=s.index('func ReadORCPhysicalDirectory(');b=s.index('// ---- protocol buffers',a)
part=s[a:b];needle='''\t\t\t\t} else {
\t\t\t\t\tq, e := pqUnzstdCheck(p, int(block), nil, true)'''
assert part.count(needle)==1
part=part.replace(needle,'''\t\t\t\t} else if kind == 2 {
\t\t\t\t\twant, n := tcVarint(p)
\t\t\t\t\tif n <= 0 || want > block {
\t\t\t\t\t\treturn nil, fmt.Errorf("ORC Snappy decoded block bound")
\t\t\t\t\t}
\t\t\t\t\tq, e := pqUnsnappy(p, int(want), nil)
\t\t\t\t\tif e != nil || len(q) != int(want) {
\t\t\t\t\t\treturn nil, cmp.Or(e, fmt.Errorf("ORC Snappy decoded length"))
\t\t\t\t\t}
\t\t\t\t\tp = q
\t\t\t\t} else {
\t\t\t\t\tq, e := pqUnzstdCheck(p, int(block), nil, true)''')
s=s[:a]+part+s[b:]
a=s.index('func (x *orcGroupRead) chunk(');b=s.index('// whole uses exact source',a);part=s[a:b];needle='\t\tcase 5:\n'
assert part.count(needle)==1
part=part.replace(needle,'''\t\tcase 2:
\t\t\twant, n := tcVarint(p)
\t\t\tif n <= 0 || want > uint64(lim) {
\t\t\t\treturn nil, fmt.Errorf("ORC group Snappy decoded block bound")
\t\t\t}
\t\t\tq, e := pqUnsnappy(p, int(want), nil)
\t\t\tif e != nil || len(q) != int(want) {
\t\t\t\treturn nil, cmp.Or(e, fmt.Errorf("ORC group Snappy decoded length"))
\t\t\t}
\t\t\tp = q
'''+needle)
s=s[:a]+part+s[b:]
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
