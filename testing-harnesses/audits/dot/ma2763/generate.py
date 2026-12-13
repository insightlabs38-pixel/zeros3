import sys
from pathlib import Path

src, dst = sys.argv[1:]
s = Path(src).read_text()
a = s.index("func agScan(")
b = s.index("\n}\n",a)+3
v = s[a:b]
sig, body = v.split("\n",1)
starts = """	if from >= int64(len(b)) {
		return nil, from, false, nil
	}
	return agScanWindow(b[from:], seq, from)
}

// agScanWindow scans bytes beginning at the supplied absolute group offset.
func agScanWindow(b []byte, seq uint64, base int64) (ents []agEnt, end int64, sealed bool, damaged []string) {
"""
body = body.replace("off := from", "off := int64(0)")
body = body.replace("ents, off, false, damaged", "ents, base + off, false, damaged")
body = body.replace("ents, off + n, true, damaged", "ents, base + off + n, true, damaged")
body = body.replace("seq, off, next", "seq, base+off, base+next")
body = body.replace("agLoc{seq, off, n, kind}", "agLoc{seq, base + off, n, kind}")
s = s[:a]+sig+"\n"+starts+body+s[b:]
a = s.index("func (s *Store) agTailLocked(")
b = s.index("\n}\n",a)+3
v = s[a:b].replace(
"""			b, err := io.ReadAll(io.NewSectionReader(g.f, 0, fi.Size()))""",
"""			from, scan := int64(0), g.end
			if ma2763Suffix && fi.Size() >= g.size && g.end >= agHeaderLen && g.end <= fi.Size() {
				from, scan = g.end, 0
			}
			b, err := io.ReadAll(io.NewSectionReader(g.f, from, fi.Size()-from))""").replace(
"""			ents, end, sealed, dmg := agScan(b, g.seq, g.end)""",
"""			if ma2763TailBytes != nil {
				*ma2763TailBytes += int64(len(b))
			}
			var ents []agEnt
			var end int64
			var sealed bool
			var dmg []string
			if scan == 0 {
				ents, end, sealed, dmg = agScanWindow(b, g.seq, from)
			} else {
				ents, end, sealed, dmg = agScan(b, g.seq, scan)
			}""")
assert "ma2763TailBytes" in v and "ma2763Suffix" in v
s = s[:a]+v+s[b:]
a = s.rindex("// agTailLocked indexes",0,a)
s=s[:a]+"""// Test-only hooks in the diagnostic engine.
var ma2763Suffix = os.Getenv("MA2763_ARM") == "suffix"
var ma2763TailBytes *int64

"""+s[a:]
Path(dst).write_text(s)
