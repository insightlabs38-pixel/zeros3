from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("type repIXSortedRefSpool struct")
j=s.index("type repIXRefSpool struct",i)
p=s[i:j]
def only(a,b):
    global p
    assert p.count(a)==1,a
    p=p.replace(a,b)
only("type repIXSortedRefSpool struct {","""type ma4008Span struct{ offset, length int64 }
type repIXSortedRefSpool struct {
 packedRunFile *os.File
 packedSpans []ma4008Span""")
only("""	first := s.f.Close()
	for _, name := range append(s.runs, name) {""","""	first := s.f.Close()
	if r := s.packedRunFile; r != nil {
		if e := r.Close(); e != nil && first == nil { first = e }
		if e := os.Remove(r.Name()); e != nil && first == nil { first = e }
	}
	for _, name := range append(s.runs, name) {""")
only("""	run, e := os.CreateTemp(filepath.Dir(s.f.Name()), "zeros3-ref-run-*")
	if e != nil {
		return e
	}
	s.runs = append(s.runs, run.Name())
	defer run.Close()""","""	var run *os.File
	var start int64
	var e error
	if ma4008Packed {
		if s.packedRunFile == nil {
			s.packedRunFile, e = os.CreateTemp(filepath.Dir(s.f.Name()), "zeros3-ref-runs-*")
			if e != nil { return e }
		}
		run = s.packedRunFile
		start, e = run.Seek(0, io.SeekCurrent)
		if e != nil { return e }
	} else {
		run, e = os.CreateTemp(filepath.Dir(s.f.Name()), "zeros3-ref-run-*")
		if e != nil { return e }
		s.runs = append(s.runs, run.Name())
		defer run.Close()
	}""")
only("""	if e = run.Close(); e != nil {
		return e
	}""","""	if ma4008Packed {
		end, e := run.Seek(0, io.SeekCurrent)
		if e != nil { return e }
		s.packedSpans = append(s.packedSpans, ma4008Span{start,end-start})
	} else if e = run.Close(); e != nil {
		return e
	}""")
only("if len(s.runs) > 512 {","if len(s.runs)+len(s.packedSpans) > 512 {")
only("			c.f.Close()","			if c.f != nil { c.f.Close() }")
only("""	heap.Init(&heads)""","""	for _, span := range s.packedSpans {
		c := &repIXrunCursor{r:bufio.NewReaderSize(io.NewSectionReader(s.packedRunFile,span.offset,span.length),4096)}
		if e := c.next(); e != nil { return e }
		heads = append(heads,c)
	}
	heap.Init(&heads)
	if ma4008Observe != nil { ma4008Observe() }""")
b.write_text(s[:i]+p+s[j:])
