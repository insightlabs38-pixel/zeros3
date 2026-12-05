from pathlib import Path
s=Path('tmp/selected/zeros3.go').read_text()
i=s.index('func repZSParse(r io.Reader')
s=s[:i]+'''// Size finite short-frame readers to their known remaining encoded bytes.
// Stream readers and non-SST callers keep the usual read-ahead defaults.
func repZSbufio(r io.Reader, usual int, hint int64) *bufio.Reader {
	if b, ok := r.(*bytes.Reader); ok && hint > 0 && hint <= 64<<10 {
		return bufio.NewReaderSize(r, max(16, min(usual, b.Len())))
	}
	return bufio.NewReaderSize(r, usual)
}

'''+s[i:]
s=s.replace('''p := &repZSparser{br: bufio.NewReaderSize(r, 1<<20), plain: plain''','''p := &repZSparser{br: repZSbufio(r, 1<<20, lim.shortFrameHint), plain: plain''',1)
i=s.index('func repZSReplayObservedHint(')
s=s[:i]+s[i:].replace('units := bufio.NewReaderSize(unitStream, 1<<16)','units := repZSbufio(unitStream, 1<<16, hint)',1)
p=Path('tmp/buffer/zeros3.go')
p.parent.mkdir(parents=True,exist_ok=True);p.write_text(s)
