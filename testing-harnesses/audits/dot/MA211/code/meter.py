from pathlib import Path
p=Path("meter/zeros3.go")
s=p.read_text()
marker="func (s *Store) nsWriteGeneration("
i=s.index(marker)
s=s[:i]+'''type ma211FileMeter struct { f *os.File; writes, bytes int }
var ma211BufSize = journalReadBuffer
var ma211WriteCount, ma211Written int
func (m *ma211FileMeter) Write(p []byte) (int,error) {
	n,e:=m.f.Write(p)
	m.writes++
	m.bytes+=n
	return n,e
}
'''+s[i:]
old='out := &nsFileOut{bw: bufio.NewWriterSize(f, journalReadBuffer), h: sha256.New()}'
assert s.count(old)==1
s=s.replace(old,'''m := &ma211FileMeter{f:f}
	defer func(){ma211WriteCount,ma211Written=m.writes,m.bytes}()
	out := &nsFileOut{bw: bufio.NewWriterSize(m, ma211BufSize), h: sha256.New()}''')
p.write_text(s)
q=Path("meter/ma211_phase_test.go")
s=q.read_text()
a='func TestMA211Checkpoint(t *testing.T) {'
assert s.count(a)==1
s=s.replace(a,a+'''
	if n,e:=strconv.Atoi(os.Getenv("MA211_BUFFER"));e==nil&&n>0{ma211BufSize=n<<10}''')
a='body, e := os.ReadFile(filepath.Join(root, "journal", nsGenName))'
assert s.count(a)==1
s=s.replace(a,'''fmt.Printf("MA211WRITE KiB=%d writes=%d bytes=%d\\n",ma211BufSize>>10,ma211WriteCount,ma211Written)
		'''+a)
q.write_text(s)
