from pathlib import Path
s=Path("base/zeros3.go").read_text()
a=s.index("func (s *Store) writeSealSegment(")
b=s.index("// retireSealedPrefix",a)
f=s[a:b]
find='''		frameAt := block.Len()
		block.Write(hdr[:])
		if _, err := io.CopyN(&block, r, plen+4); err != nil {
			return m, fmt.Errorf("journal seal: read at %d: %w", at, err)
		}
		fb := block.Bytes()[frameAt:]'''
put='''		frameLen := journalHeaderSize + int(plen) + 4
		block.Grow(frameLen)
		fb := block.AvailableBuffer()[:frameLen]
		copy(fb, hdr[:])
		for tail := fb[journalHeaderSize:]; len(tail) > 0; {
			n, err := r.Read(tail)
			tail = tail[n:]
			if len(tail) > 0 && err != nil {
				return m, fmt.Errorf("journal seal: read at %d: %w", at, err)
			}
		}
		block.Write(fb)'''
assert f.count(find)==1
Path("direct-buffer/zeros3.go").write_text(s[:a]+f.replace(find,put)+s[b:])
