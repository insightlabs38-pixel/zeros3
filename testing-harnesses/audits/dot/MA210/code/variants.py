from pathlib import Path
s=Path("base/zeros3.go").read_text()

def subst(s,o,n):
    assert s.count(o)==1,o
    return s.replace(o,n)

def bounded(s):
    return subst(s,"""			buf := make([]byte, 1<<20)
			for s := range todo {
				if errs[w] = s.verify(buf);""","""			var buf []byte
			for s := range todo {
				want := int(max(int64(1), min(int64(1<<20), s.meta.Size-sha256.Size)))
				if cap(buf) < want {
					buf = make([]byte, min(1<<20, max(want, 2*cap(buf))))
				}
				if errs[w] = s.verify(buf[:want]);""")

def fused(s):
    a=s.index("func (s *sealSegRef) index(")
    b=s.index("// block returns",a)
    f=s[a:b]
    f=subst(f,"""	defer f.Close()
	hdr := make([]byte, sealSegHeaderSize)""","""	defer f.Close()
	out, err := s.indexFile(f, store)
	if err != nil {
		return nil, err
	}
	s.idx = out
	return out, nil
}

func (s *sealSegRef) indexFile(f *os.File, store [16]byte) ([]sealIndexEntry, error) {
	hdr := make([]byte, sealSegHeaderSize)""")
    f=f.replace("""	s.idx = out
	return out, nil
}

""","""	return out, nil
}

""",1) if False else f
    i=f.index("func (s *sealSegRef) indexFile")
    f=f[:i]+subst(f[i:],"""	s.idx = out
	return out, nil""","""	return out, nil""")
    s=s[:a]+f+s[b:]
    a=s.index("func (s *sealSegRef) verify(")
    b=s.index("// openJournalLog",a)
    f=s[a:b]
    f=subst(f,"""	defer f.Close()
	fi, err := f.Stat()""","""	defer f.Close()
	return s.verifyFile(f, buf)
}

func (s *sealSegRef) verifyFile(f *os.File, buf []byte) error {
	fi, err := f.Stat()""")
    s=s[:a]+f+s[b:]
    q="buf[:want]" if "buf[:want]" in s[s.index("func (st *sealState) verifySegments"):a] else "buf"
    orig="""				if errs[w] = s.verify(Q); errs[w] != nil {
					return
				}
				s.mu.Lock()
				s.idx = nil // parsed lazily, from the verified file
				s.mu.Unlock()
				if _, errs[w] = s.index(st.desc.Store); errs[w] != nil {
					return
				}""".replace("Q",q)
    new="""				if errs[w] = s.verifyIndex(Q, st.desc.Store); errs[w] != nil {
					return
				}""".replace("Q",q)
    s=subst(s,orig,new)
    marker="func (s *sealSegRef) verify(buf []byte) error {"
    return subst(s,marker,"""// verifyIndex checks and indexes a new immutable segment through the same file.
func (s *sealSegRef) verifyIndex(buf []byte, store [16]byte) error {
	f, err := os.Open(s.path)
	if err != nil {
		return sealDamage("segment %s: %v", filepath.Base(s.path), err)
	}
	defer f.Close()
	if err := s.verifyFile(f, buf); err != nil {
		return err
	}
	idx, err := s.indexFile(f, store)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.idx = idx
	s.mu.Unlock()
	return nil
}

"""+marker)

for name, txt in {"bounded":bounded(s),"fused":fused(s),"combined":fused(bounded(s))}.items():
    Path(name,"zeros3.go").write_text(txt)
