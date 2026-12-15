import sys
from pathlib import Path

inp, out=map(Path,sys.argv[1:])
s=inp.read_text()
beg=s.index("func zipReadRange(")
end=s.index("// =============================================================================",beg)
p=s[beg:end]
def ins(a,b):
    global p
    if p.count(a)!=1:
        raise ValueError(a)
    p=p.replace(a,b)
ins("for k := lo; k < hi; k++ {\n\t\t\twg.Add(1)", """for k := lo; k < hi; k++ {
			if ma3718Mode == 2 && segs[k].kind == zipSegRaw {
				q := &segs[k]
				outs[k-lo] = q.raw[max(off, q.out)-q.out:min(end, q.out+q.outLen)-q.out]
				ma3718Raw.Add(1)
				continue
			}
			wg.Add(1)""")
ins("defer func() { <-sem; wg.Done() }()\n\t\t\t\tvar b bytes.Buffer", """defer func() { <-sem; wg.Done() }()
				if ma3718Mode == 1 && segs[k].kind == zipSegRaw {
					q := &segs[k]
					outs[k-lo] = q.raw[max(off, q.out)-q.out:min(end, q.out+q.outLen)-q.out]
					ma3718Raw.Add(1)
					return
				}
				var b bytes.Buffer""")
out.write_text(s[:beg]+p+s[end:])
