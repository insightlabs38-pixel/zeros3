from pathlib import Path

s=Path("base/zeros3.go").read_text()
a=s.index("func (s *Store) writeSealSegment(")
b=s.index("// retireSealedPrefix",a)
body=s[a:b]

def sub(t,o,n):
    assert t.count(o)==1, o
    return t.replace(o,n)

def direct(t):
    t=sub(t,"var block bytes.Buffer","var block []byte")
    t=t.replace("block.Len()","len(block)").replace("block.Bytes()","block")
    t=sub(t,"block.Reset()","block = block[:0]")
    return sub(t,"""		frameAt := len(block)
		block.Write(hdr[:])
		if _, err := io.CopyN(&block, r, plen+4); err != nil {
			return m, fmt.Errorf("journal seal: read at %d: %w", at, err)
		}
		fb := block[frameAt:]""","""		frameAt := len(block)
		frameLen := journalHeaderSize + int(plen) + 4
		block = slices.Grow(block, frameLen)[:frameAt+frameLen]
		fb := block[frameAt:]
		copy(fb, hdr[:])
		if n, err := io.ReadFull(r, fb[journalHeaderSize:]); err != nil || n != int(plen)+4 {
			if err == io.ErrUnexpectedEOF {
				err = io.EOF // io.CopyN reports EOF for a short frame
			}
			return m, fmt.Errorf("journal seal: read at %d: %w", at, cmp.Or(err, io.EOF))
		}""")

def predigest(t):
    t=sub(t,"""	if _, err := tmp.Write(h.Sum(nil)); err != nil {
		return m, err
	}""","""	var trailer [sha256.Size]byte
	h.Sum(trailer[:0])
	if _, err := tmp.Write(trailer[:]); err != nil {
		return m, err
	}
	// Derive the whole-file digest from the exact staged body and trailer;
	// verify that same digest from a separate open after Sync.
	h.Write(trailer[:])
	h.Sum(m.SHA[:0])""")
    return sub(t,"""	hf := sha256.New()
	if n, err := io.Copy(hf, io.NewSectionReader(tmp, 0, m.Size)); err != nil || n != m.Size {
		return m, cmp.Or(err, io.ErrUnexpectedEOF)
	}
	copy(m.SHA[:], hf.Sum(nil))
""","")

def bounded(t):
    t=sub(t,"r := bufio.NewReaderSize(io.NewSectionReader(src, start, limit-start), journalReadBuffer)","""	remaining := limit - start
	buffer := int(min(int64(journalReadBuffer), max(int64(journalHeaderSize), remaining)))
	r := bufio.NewReaderSize(io.NewSectionReader(src, start, remaining), buffer)""".lstrip())
    return sub(t,"ref.verify(make([]byte, 1<<20))","ref.verify(make([]byte, min(1<<20, size)))")

for name,phase in {"direct":direct(body),"predigest":predigest(body),"bounded":bounded(body),"combined":bounded(predigest(direct(body)))}.items():
    Path(name,"zeros3.go").write_text(s[:a]+phase+s[b:])
