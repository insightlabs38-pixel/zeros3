from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func newNSView[');b=s.index('// seek repositions the view',a)
q=s[a:b]
q=q.replace('for _, blocks := range layers {','''for _, blocks := range layers {
		if ma1662View >= 1 && len(blocks) == 0 {
			continue
		}''')
q=q.replace('func (v *nsView[V]) next() bool {','''func (v *nsView[V]) next() bool {
	if ma1662View >= 2 && len(v.layers) == 0 {
		if v.base.err != nil {
			v.err = v.base.err
			return false
		}
		if !v.base.ok {
			return false
		}
		v.key = append(v.key[:0],v.base.key...)
		v.from = -1
		v.payload = v.base.payload
		v.base.next()
		return true
	}''')
assert q.count('ma1662View')==2
s=s[:a]+'var ma1662View int\n\n'+q+s[b:]
p.write_text(s)
