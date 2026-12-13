from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func (s *Store) agVerify(")
b=s.index("\n}\n",a)+3
v=s[a:b]
x="""	defer x.mu.RUnlock()
	for _, q := range slices.Sorted(maps.Keys(x.groups)) {"""
assert v.count(x)==1
v=v.replace(x,"""	defer x.mu.RUnlock()
	var scratch []byte
	for _, q := range slices.Sorted(maps.Keys(x.groups)) {""")
x="""		b, err := io.ReadAll(io.NewSectionReader(g.f, 0, g.end))
		if err != nil {"""
assert v.count(x)==1
v=v.replace(x,"""		var b []byte
		var err error
		if (ma2766VerifyMode == "direct" || ma2766VerifyMode == "reuse") && g.end > 0 && g.end <= 2<<20 {
			if ma2766VerifyMode == "direct" {
				b = make([]byte, int(g.end))
			} else {
				if cap(scratch) < int(g.end) {
					scratch = make([]byte, int(g.end))
				}
				b = scratch[:int(g.end)]
			}
			var n int
			n, err = g.f.ReadAt(b, 0)
			b = b[:n]
			// ReadAll treats an ordinary backing-file EOF as a short
			// buffer; preserve that path (including existing checks).
			if err == io.EOF {
				err = nil
			}
		} else {
			b, err = io.ReadAll(io.NewSectionReader(g.f, 0, g.end))
		}
		if err != nil {""")
i=s.rindex("// agVerify checks",0,a)
s=s[:i]+'var ma2766VerifyMode = os.Getenv("MA2766_MODE")\n\n'+s[i:a]+v+s[b:]
Path(sys.argv[2]).write_text(s)
