"""Within one ReadAt, keep current piece cursor instead of repeated search."""
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
i=s.index('func (q *pieceSeq) ReadAt('); j=s.index('type authPinBody',i)
p=s[i:j]
before='''	n := 0
	for n < len(p) && off < q.size {
		i := sort.Search(len(q.offs), func(i int) bool { return q.offs[i] > off }) - 1'''
after='''	n, i := 0, -1
	if len(p) != 0 && off < q.size {
		last := q.lastI
		if last >= 0 && q.offs[last] <= off && off < q.offs[last]+q.pieces[last].Len {
			i = last
		} else {
			i = sort.Search(len(q.offs), func(i int) bool { return q.offs[i] > off }) - 1
		}
	}
	for n < len(p) && off < q.size {'''
assert p.count(before)==1
p=p.replace(before,after)
old='''		n += c
		off += int64(c)
	}'''
new='''		n += c
		off += int64(c)
		if i+1 < len(q.offs) && off >= q.offs[i+1] {
			i++
		}
	}'''
assert p.count(old)==1
p=p.replace(old,new)
Path(b).write_text(s[:i]+p+s[j:])
