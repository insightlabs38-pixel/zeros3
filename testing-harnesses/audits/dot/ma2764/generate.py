from pathlib import Path
import sys

s=Path(sys.argv[1]).read_text()

def rep(a,b):
    global s
    assert s.count(a)==1, a
    s=s.replace(a,b)

a="func agReadSeal(f *os.File, seq uint64, size int64) (ents []agEnt, end int64, ok bool) {"
rep(a,a+"""
	return agReadSealScratch(f, seq, size, nil)
}

type agSealScratch struct {
	b []byte
}

var ma2764Mode = os.Getenv("MA2764_MODE")

func agReadSealScratch(f *os.File, seq uint64, size int64, scratch *agSealScratch) (ents []agEnt, end int64, ok bool) {""")
rep("""	buf := make([]byte, size-agTrailerLen-so)
	if _, err := f.ReadAt(buf, so);""","""	nseal := size-agTrailerLen-so
	var buf []byte
	if scratch != nil && nseal <= 512<<10 {
		if int64(cap(scratch.b)) < nseal {
			scratch.b = make([]byte, nseal)
		}
		buf = scratch.b[:nseal]
	} else {
		buf = make([]byte, nseal)
	}
	if _, err := f.ReadAt(buf, so);""")
a="""	p = p[k:]
	prev := int64(agHeaderLen)"""
rep(a,"""	p = p[k:]
	if (ma2764Mode == "hint" || ma2764Mode == "both") && cnt != 0 {
		ents = make([]agEnt, 0, min(int(cnt), 8192))
	}
	prev := int64(agHeaderLen)""")
a="func agOpenGroup(path string, seq uint64) (*agGroup, error) {"
rep(a,a+"""
	return agOpenGroupScratch(path, seq, nil)
}

func agOpenGroupScratch(path string, seq uint64, scratch *agSealScratch) (*agGroup, error) {""")
rep("""	if ents, end, ok := agReadSeal(f, seq, g.size); ok {""",
    """	if ents, end, ok := agReadSealScratch(f, seq, g.size, scratch); ok {""")
rep("""	slices.Sort(seqs)
	for _, q := range seqs {
		g, err := agOpenGroup(s.agPath(q), q)""",
    """	slices.Sort(seqs)
	var scratch *agSealScratch
	if ma2764Mode == "scratch" || ma2764Mode == "both" {
		scratch = &agSealScratch{}
	}
	for _, q := range seqs {
		g, err := agOpenGroupScratch(s.agPath(q), q, scratch)""")
Path(sys.argv[2]).write_text(s)
