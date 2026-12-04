from pathlib import Path
import sys
p=Path("zeros3.go")
s=p.read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
v=sys.argv[1]
if v=="iter":
    a=s.index("func (t *nsTable) iter(from string) *nsTableIter")
    z=s.index("\nfunc (it *nsTableIter) load()",a)
    body=s[a:z]
    body=body.replace('it := &nsTableIter{t: t}\n', 'it := &nsTableIter{t: t}\n it.seek(from)\n return it\n}\n\nfunc (it *nsTableIter) seek(from string) {\n t:=it.t\n *it=nsTableIter{t:t,key:it.key[:0]}\n',1)
    start=body.index("func (it *nsTableIter) seek")
    body=body[:start]+body[start:].replace("return it","return").replace("\n\treturn\n}", "\n}")
    s=s[:a]+body+s[z:]
    edit("v.base = v.base.t.iter(k)", "v.base.seek(k)")
elif v=="merge":
    edit("""		var low []byte
		have := false
		if v.base.ok {
			low, have = v.base.key, true
		}
		for _, l := range v.layers {
			if l.valid() && (!have || nsCmpBS(low, l.cur().k) > 0) {
				v.key = append(v.key[:0], l.cur().k...)
				low, have = v.key, true
			}
		}
		if !have {
			return false
		}
		v.key = append(v.key[:0], low...)""","""		var low string
		overlay := false
		for _, l := range v.layers {
			if l.valid() && (!overlay || l.cur().k < low) {
				low, overlay = l.cur().k, true
			}
		}
		if !v.base.ok && !overlay {
			return false
		}
		if overlay && (!v.base.ok || nsCmpBS(v.base.key, low) > 0) {
			v.key = append(v.key[:0], low...)
		} else {
			v.key = append(v.key[:0], v.base.key...)
		}""")
elif v=="metakey":
    edit("""		key := append(bytes.Clone(last[:shared]), r.take(suffix)...)
		value := r.take(size)
		if r.err != nil || bytes.Compare(key, last) <= 0 {
			return 0, nil, errors.New("invalid or unordered metadata row")
		}""","""		tail := r.take(suffix)
		value := r.take(size)
		if r.err != nil {
			return 0, nil, errors.New("invalid or unordered metadata row")
		}
		key := make([]byte, shared+suffix)
		copy(key, last[:shared])
		copy(key[shared:], tail)
		if bytes.Compare(key, last) <= 0 {
			return 0, nil, errors.New("invalid or unordered metadata row")
		}""")
elif v=="genbuf":
    edit("io.CopyBuffer(h, io.NewSectionReader(f, 0, body), make([]byte, 1<<20))",
         "io.CopyBuffer(h, io.NewSectionReader(f, 0, body), make([]byte, min(body, 1<<20)))")
else: raise ValueError(v)
p.write_text(s)
