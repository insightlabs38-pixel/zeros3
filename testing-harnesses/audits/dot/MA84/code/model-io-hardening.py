from pathlib import Path
p=Path('tmp/pool/zeros3.go');s=p.read_text()
i=s.index('func repSTParse(');j=s.index('// Port source: zeros3-z3/ggufz3/gguf.go\nvar (',i)
data=s[i:j]
data=data.replace('''	if _, err := r.ReadAt(hdr, 8); err != nil && !(err == io.EOF && n == uint64(len(hdr))) {
		return nil, err
	}''','''	if err := repSTreadFullAt(r, hdr, 8); err != nil {
		return nil, err
	}''')
data=data.replace('''	if _, err := r.ReadAt(b, f.DataStart+t.Begin+off); err != nil && !(err == io.EOF && int64(len(b)) == n) {
		return nil, err
	}''','''	if err := repSTreadFullAt(r, b, f.DataStart+t.Begin+off); err != nil {
		return nil, err
	}''')
a=data.index('// Port source: zeros3-z3/st/st.go\nfunc repSTisJSONSpace')
data=data[:a]+'''// Accept an EOF only when ReaderAt supplied the complete slice.
func repSTreadFullAt(r io.ReaderAt, p []byte, off int64) error {
	n, err := r.ReadAt(p, off)
	if err != nil && err != io.EOF {
		return err
	}
	if n != len(p) {
		return io.ErrUnexpectedEOF
	}
	return nil
}

'''+data[a:]
data=data.replace('''	if _, err := w.Write(pre[:]); err != nil {
		return err
	}
	if _, err := w.Write(f.Header); err != nil {
		return err
	}''','''	for _, p := range [][]byte{pre[:], f.Header} {
		n, err := w.Write(p)
		if err != nil {
			return err
		}
		if n != len(p) {
			return io.ErrShortWrite
		}
	}''')
data=data.replace('''		if _, err := io.Copy(w, io.NewSectionReader(src, f.DataStart+t.Begin, t.Size())); err != nil {''','''		if _, err := io.CopyN(w, io.NewSectionReader(src, f.DataStart+t.Begin, t.Size()), t.Size()); err != nil {''')
s=s[:i]+data+s[j:]
path=Path('tmp/model-io/zeros3.go');path.parent.mkdir(parents=True,exist_ok=True);path.write_text(s)
