from pathlib import Path
import sys,difflib
s=Path(sys.argv[1]).read_text()
a='''\tvar top []volRow
\tfor b := range l.blocks {
\t\tif b >= b0 && b < b1 {
\t\t\ttop = append(top, volRow{start: b, n: 1, kind: volData})
\t\t}
\t}
\tslices.SortFunc(top, func(a, b volRow) int { return cmp.Compare(a.start, b.start) })
\treturn volMerge(volClip(l.rows, b0, b1), top)'''
b='''\tvar top []volRow
\t// For a narrow interval, exact keyed lookups avoid enumerating the
\t// entire dirty layer; the resulting rows are already sorted.
\tif b1 >= b0 && b1-b0 <= uint64(len(l.blocks))/4 {
\t\tfor b := b0; b < b1; b++ {
\t\t\tif _, ok := l.blocks[b]; ok {
\t\t\t\ttop = append(top, volRow{start: b, n: 1, kind: volData})
\t\t\t}
\t\t}
\t} else {
\t\tfor b := range l.blocks {
\t\t\tif b >= b0 && b < b1 {
\t\t\t\ttop = append(top, volRow{start: b, n: 1, kind: volData})
\t\t\t}
\t\t}
\t\tslices.SortFunc(top, func(a, b volRow) int { return cmp.Compare(a.start, b.start) })
\t}
\treturn volMerge(volClip(l.rows, b0, b1), top)'''
assert s.count(a)==1
p=s.replace(a,b)
Path('studies/2748/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),p.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
