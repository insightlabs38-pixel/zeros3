from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func (s *repIXSortedRefSpool) spill(")
j=s.index("type repIXRefSpool struct",i)
p=s[i:j]
def only(a,b):
    global p
    assert p.count(a)==1,a
    p=p.replace(a,b)
p=p.replace("s.flushRun()", "s.flushRun(false)")
only("""	if _, e = s.w.Write(s.mem); e != nil {
		return e
	}
	s.mem = nil
	return s.flushRun(false) // the staged index (any length) becomes the first run""","""	// The first run's payload is already resident. Write it directly
	// in sorted order; only later runs need the scratch data file.
	e = s.flushRun(true)
	s.mem = nil
	return e""")
only("flushRun() error {","flushRun(inMemory bool) error {")
k=p.index("func (s *repIXSortedRefSpool) flushRun(")
l=p.index("type repIXrunCursor struct",k)
f=p[k:l]
anchor="		if cap(buf) < int(x.n) {"
assert f.count(anchor)==1
f=f.replace(anchor,"""		if inMemory {
			if _, e = w.Write(s.mem[x.dataOff:x.dataOff+int64(x.n)]); e != nil {
				return e
			}
			continue
		}
"""+anchor)
t="	if e = s.f.Truncate(0);"
u="	s.chunkSize = 0"
start,end=f.index(t),f.index(u)
f=f[:start]+"	if !inMemory {\n"+f[start:end]+"	}\n"+f[end:]
p=p[:k]+f+p[l:]
b.write_text(s[:i]+p+s[j:])
