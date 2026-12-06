from pathlib import Path
p=Path('work/zeros3.go')
s=p.read_text()
a=s.index('func scanPackLayout(')
b=s.index('\nfunc ',a+2)
orig=s[a:b]
sig=orig[:orig.index(' {\n')+3]
s=s[:a]+orig.replace(sig,sig+'''	if lr125Mode == -5 || lr125Mode == -6 {
		return lr125ScanBatched(f,size,br,start,visit)
	}
''',1)+s[b:]
f=orig.replace('func scanPackLayout(', 'func lr125ScanBatched(',1)
x=f.index('\t// buf and e escape')
y=f.index('\te := new(packEntry)',x)
f=f[:x]+f[y:]
x=f.index('\tfor i := uint64(0); i < count; i++ {')
y=f.index('\t\t*e = packEntry{}',x)
f=f[:x]+'''	const width = packIndexEntrySize
	for i := uint64(0); i < count; {
		want := int(min(count-i, uint64(br.Size()/width))) * width
		if want == 0 { want = width }
		page, peekErr := br.Peek(want)
		full := len(page) / width
		for k := 0; k < full; k++ {
			buf := page[k*width:(k+1)*width]
'''+f[y:]
x=f.index('\t\tlast = *e')
y=f.index('\tif next != indexOff',x)
f=f[:x]+'''			last = *e
			i++
		}
		if full*width < want {
			if peekErr == io.EOF && len(page)%width != 0 { peekErr = io.ErrUnexpectedEOF }
			return bodySHA, fmt.Errorf("pack: reading index entry %d: %w", i, peekErr)
		}
		crc = crc32.Update(crc, packCRC, page)
		_, _ = br.Discard(want) // Peek proved that all these bytes are buffered.
	}
'''+f[y:]
s=s[:b+len(s)-len(p.read_text())]+ '\n'+f+s[b+len(s)-len(p.read_text()):]
s=s.replace('case 0, -2, -3, -4:', 'case 0, -2, -3, -4, -5, -6:')
s=s.replace('lr125Mode == -2 || lr125Mode == -4 { n', 'lr125Mode == -2 || lr125Mode == -4 || lr125Mode == -6 { n')
p.write_text(s)
