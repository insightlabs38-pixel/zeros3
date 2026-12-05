"""Independent cold-layout ablations; validate headers before allocating the exact segment count."""
from pathlib import Path
import sys
src, mode, dst = sys.argv[1:]
s=Path(src).read_text()
def once(p, a, b):
 assert p.count(a)==1,(p.count(a),a)
 return p.replace(a,b)
a=s.index("func zsLayout(")
b=s.index("// zsBlockSizes",a)
p=s[a:b]
cap=mode in {"capacity","layout-all"}
hdr=mode in {"headers","layout-all"}
if cap:
 # Count exact width from already-decoded Frame metadata. The skeleton Header
 # checksum flag is its frame header descriptor's bit 2, not content checksum bytes.
 p=once(p,"var segs []zsSeg", """count := len(s.Frames)
	for i := range s.Frames {
		f := &s.Frames[i]
		if !f.Skippable {
			count += len(f.Blocks)
			if len(f.Header) != 0 && f.Header[0]&4 != 0 { count++ }
		}
	}
	segs := make([]zsSeg, 0, count)""")
if hdr:
 p=once(p,"func zsLayout(s *repZSSkeleton, sizes []uint64, total int64) ([]zsSeg, error) {", """func zsLayout(s *repZSSkeleton, sizes []uint64, total int64) ([]zsSeg, error) {
	return zsLayoutHeaders(s, sizes, total, nil)
}

func zsLayoutHeaders(s *repZSSkeleton, sizes []uint64, total int64, hdrs []*repZSframeHdr) ([]zsSeg, error) {""")
 p=once(p,"segs = append(segs, zsSeg{pos, 4 + int64(len(f.Header))", """if hdrs != nil { hdrs[fi] = fh }
		segs = append(segs, zsSeg{pos, 4 + int64(len(f.Header))""")
s=s[:a]+p+s[b:]
if hdr:
 # Other audited consumers only need segments.
 a=s.index("func newZsSeek(");b=s.index("func boolInt",a)
 p=s[a:b]
 p=once(p,"segs, err := zsLayout(s, sizes, c.Rep.Size)","hdrs := make([]*repZSframeHdr, len(s.Frames))\n\tsegs, err := zsLayoutHeaders(s, sizes, c.Rep.Size, hdrs)")
 p=once(p,"hdrs: make([]*repZSframeHdr, len(s.Frames))","hdrs: hdrs")
 i=p.index("\tfor fi := range s.Frames {"); j=p.index("\tif last :=",i)
 p=p[:i]+p[j:]
 s=s[:a]+p+s[b:]
Path(dst).write_text(s)
