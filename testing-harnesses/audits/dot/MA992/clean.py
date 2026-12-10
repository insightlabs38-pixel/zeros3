from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func (b *repBuilder) encodeExe(');b=s.index('// exeLoad parses',a);r=s[a:b]
old='''	if _, err := io.MultiWriter(f, digest).Write(append(data, ut...)); err != nil {
		return nil, err
	}'''
assert r.count(old)==1
r=r.replace(old,'''	// The canonical stream is the normalized image followed by its unit roster.
	// Write them without allocating a second copy of the entire image.
	w := io.MultiWriter(f, digest)
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if _, err := w.Write(ut); err != nil {
		return nil, err
	}''')
(p/'source'/'zeros3.go').write_text(s[:a]+r+s[b:])
