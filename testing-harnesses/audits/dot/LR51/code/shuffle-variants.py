from pathlib import Path
s=Path('tmp/native/zeros3.go').read_text()
enc='''	switch w {
	case 2:
		n := len(src) / 2
		a, b := dst[:n], dst[n:2*n]
		for i := range a {
			a[i], b[i] = src[i*2], src[i*2+1]
		}
		return
	case 4:
		n := len(src) / 4
		a, b, c, d := dst[:n], dst[n:2*n], dst[2*n:3*n], dst[3*n:4*n]
		for i := range a {
			k := i * 4
			a[i], b[i], c[i], d[i] = src[k], src[k+1], src[k+2], src[k+3]
		}
		return
	}
'''
dec='''	switch w {
	case 2:
		a, b := src[:e], src[e:2*e]
		for i := range a {
			dst[2*i], dst[2*i+1] = a[i], b[i]
		}
		return
	case 4:
		a, b, c, d := src[:e], src[e:2*e], src[2*e:3*e], src[3*e:4*e]
		for i := range a {
			k := 4 * i
			dst[k], dst[k+1], dst[k+2], dst[k+3] = a[i], b[i], c[i], d[i]
		}
		return
	}
'''
i=s.index('func repMDunplane(')
mid=s.index('\tfor p := 0; p < w;',i)
x=s[:mid]+dec+s[mid:]
i=x.index('func repMDplaneOne(')
mid=x.index('\te := len(src) / w',i)
x=x[:mid]+enc+x[mid:]
p=Path('tmp/unroll/zeros3.go');p.parent.mkdir(parents=True,exist_ok=True);p.write_text(x)

a=x.index('func repMDunplane(')
b=x.index('\t\tfor i := range a {',a)
x=x[:b]+'''		i := 0
		for ; i+4 <= e; i += 4 {
			lo := repMDspreadBytes(binary.LittleEndian.Uint32(a[i:]))
			hi := repMDspreadBytes(binary.LittleEndian.Uint32(b[i:]))
			binary.LittleEndian.PutUint64(dst[2*i:], lo|hi<<8)
		}
		for ; i < e; i++ {
'''+x[b+len('\t\tfor i := range a {\n'):]
a=x.index('func repMDplaneOne(')
b=x.index('\t\tfor i := range a {',a)
x=x[:b]+'''		i := 0
		for ; i+4 <= n; i += 4 {
			q := binary.LittleEndian.Uint64(src[2*i:])
			binary.LittleEndian.PutUint32(a[i:], repMDcollectBytes(q))
			binary.LittleEndian.PutUint32(b[i:], repMDcollectBytes(q>>8))
		}
		for ; i < n; i++ {
'''+x[b+len('\t\tfor i := range a {\n'):]
a=x.index('func repMDplaneOne(')
x=x[:a]+'''func repMDcollectBytes(v uint64) uint32 {
	v &= 0x00ff00ff00ff00ff
	v = (v | v>>8) & 0x0000ffff0000ffff
	return uint32(v | v>>16)
}
func repMDspreadBytes(u uint32) uint64 {
	v := uint64(u)
	v = (v | v<<16) & 0x0000ffff0000ffff
	return (v | v<<8) & 0x00ff00ff00ff00ff
}

'''+x[a:]
p=Path('tmp/swar/zeros3.go');p.parent.mkdir(parents=True,exist_ok=True);p.write_text(x)

# Paired confirmation selected SWAR collection on write, simple interleave on
# read. Width four is the same straight-line code in both experiments.
u=Path('tmp/unroll/zeros3.go').read_text()
a=x.index('func repMDunplane(')
b=x.index('func repMDcollectBytes(',a)
i=u.index('func repMDunplane(')
j=u.index('func repMDplaneOne(',i)
k=x.index('func repMDspreadBytes(',b)
l=x.index('func repMDplaneOne(',k)
q=Path('tmp/selected/zeros3.go');q.parent.mkdir(parents=True,exist_ok=True)
one='// planeOne writes one already bounded chunk. Source and destination are distinct.\n'
q.write_text(x[:a]+u[i:j].replace(one,'')+x[b:k]+one+x[l:])
