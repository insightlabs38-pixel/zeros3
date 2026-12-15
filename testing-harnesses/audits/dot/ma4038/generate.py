from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('type repIXSortedRefSpool struct')
j=s.index('type repIXRefSpool struct',i)
p=s[i:j]
def only(a,b):
    global p
    assert p.count(a)==1,a
    p=p.replace(a,b)
only('runs                   []string','runFile *os.File\n runs []repIXsortRun')
only('type repIXSortedRefSpool struct {','type repIXsortRun struct { off, n int64 }\n\ntype repIXSortedRefSpool struct {')
only("""	for _, name := range append(s.runs, name) {
		if e := os.Remove(name); e != nil && first == nil {
			first = e
		}
	}""","""	if e:=os.Remove(name);e!=nil&&first==nil {first=e}
    if run:=s.runFile;run!=nil {
        if e:=run.Close();e!=nil&&first==nil {first=e}
        if e:=os.Remove(run.Name());e!=nil&&first==nil {first=e}
    }""")
only("""	run, e := os.CreateTemp(filepath.Dir(s.f.Name()), "zeros3-ref-run-*")
	if e != nil {
		return e
	}
	s.runs = append(s.runs, run.Name())
	defer run.Close()
	w := bufio.NewWriterSize(run, 64<<10)""","""	var e error
    if s.runFile == nil {
       s.runFile,e=os.CreateTemp(filepath.Dir(s.f.Name()),"zeros3-ref-runs-*")
       if e!=nil{return e}
    }
    start,e:=s.runFile.Seek(0,io.SeekCurrent)
    if e!=nil{return e}
    w := bufio.NewWriterSize(s.runFile, 64<<10)""")
only("""	if e = run.Close(); e != nil {
		return e
	}""","""	end,e:=s.runFile.Seek(0,io.SeekCurrent)
    if e!=nil{return e}
    s.runs=append(s.runs,repIXsortRun{start,end-start})""")
only("""type repIXrunCursor struct {
	f   *os.File
	r   *bufio.Reader""","""type repIXrunCursor struct {
	r   *bufio.Reader""")
only("""	var cursors []*repIXrunCursor
	defer func() {
		for _, c := range cursors {
			c.f.Close()
		}
	}()
	var heads repIXrunHeap
	for _, name := range s.runs {
		f, e := os.Open(name)
		if e != nil {
			return e
		}
		c := &repIXrunCursor{f: f, r: bufio.NewReaderSize(f, 4096)}
		cursors = append(cursors, c)""","""	var heads repIXrunHeap
	for _, run := range s.runs {
		c := &repIXrunCursor{r:bufio.NewReaderSize(io.NewSectionReader(s.runFile,run.off,run.n),4096)}
        var e error""")
b.write_text(s[:i]+p+s[j:])
