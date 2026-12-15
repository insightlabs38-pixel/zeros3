from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index('func (p *repGTPack) Resolve()')
hi=s.index('func (p *repGTPack) Object(',lo)
p=s[lo:hi]
x='''	ids := make(map[string]int, n)
	done := 0'''
assert p.count(x)==1
p=p.replace(x,'''	ids := make(map[string]int, n)
	if len(roots) == n {
		// No descendant can require a root payload. Verify the very same
		// compressed stream while hashing it, without retaining plaintext.
		for _, r := range roots {
			e := &p.Entries[r]
			t := repGTObjType(e.Kind)
			h := p.Algo.New()
			_, _ = h.Write(repGTCanonHeader(t, e.Size))
			if err := p.InflateTo(r, h); err != nil {
				return st, err
			}
			st.Inflated += e.Size
			st.Full++
			e.Type, e.RSize, e.Depth = t, e.Size, 0
			e.ID = h.Sum(nil)
			if _, dup := ids[string(e.ID)]; dup {
				return st, repGTErrUnsupported
			}
			ids[string(e.ID)] = r
		}
		p.ids, p.resolved = ids, true
		return st, nil
	}
	done := 0''')
b.write_text(s[:lo]+p+s[hi:])
