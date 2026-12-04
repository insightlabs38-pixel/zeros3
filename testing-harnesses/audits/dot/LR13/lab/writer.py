from pathlib import Path
s = Path("selected/zeros3.go").read_text()
anchor = "func (b *trackedBody) Close() error {"
assert s.count(anchor) == 1
Path("writer").mkdir(exist_ok=True)
Path("writer/zeros3.go").write_text(s.replace(anchor, '''// WriteTo forwards the fast write of the underlying bytes.Reader.
 // Buffer ownership still ends exclusively at Close.
func (b *trackedBody) WriteTo(w io.Writer) (int64, error) {
	return io.Copy(w, b.Reader)
}

'''.replace("\n //","\n//")+anchor))
