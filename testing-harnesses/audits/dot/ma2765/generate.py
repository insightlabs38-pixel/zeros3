from pathlib import Path
import sys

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

// agScanWindow scans a buffer whose first byte is at the absolute group
// offset base. Its returned locations and damage ranges stay absolute.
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
v=s[a:b]
old="""			b, err := io.ReadAll(io.NewSectionReader(g.f, 0, fi.Size()))
			if err != nil {
				return err
			}
			g.size = fi.Size()
			ents, end, sealed, dmg := agScan(b, g.seq, g.end)"""
new="""			// The indexed prefix is unchanged on ordinary append. Use the
			// last valid frame, not the observed size: an earlier read may
			// have ended in an incomplete frame. Keep the old scan on shrink.
			var from int64
			if fi.Size() >= g.size && g.end >= agHeaderLen && g.end <= fi.Size() {
				from = g.end
			}
			b, err := io.ReadAll(io.NewSectionReader(g.f, from, fi.Size()-from))
			if err != nil {
				return err
			}
			g.size = fi.Size()
			var ents []agEnt
			var end int64
			var sealed bool
			var dmg []string
			if from != 0 {
				ents, end, sealed, dmg = agScanWindow(b, g.seq, from)
			} else {
				ents, end, sealed, dmg = agScan(b, g.seq, g.end)
			}"""
assert v.count(old)==1
s=s[:a]+v.replace(old,new)+s[b:]
Path(dst).write_text(s)
