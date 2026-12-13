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
		if g.end > 0 && g.end <= 2<<20 {
			size := int(g.end)
			if cap(scratch) < size {
				scratch = make([]byte, size)
			}
			var n int
			n, err = g.f.ReadAt(scratch[:size], 0)
			b = scratch[:n]
			// Like the old io.ReadAll, let the existing frame and seal
			// checks see a shortened read when the backing file hits EOF.
			if err == io.EOF {
				err = nil
			}
		} else {
			b, err = io.ReadAll(io.NewSectionReader(g.f, 0, g.end))
		}
		if err != nil {""")
Path(sys.argv[2]).write_text(s[:a]+v+s[b:])
