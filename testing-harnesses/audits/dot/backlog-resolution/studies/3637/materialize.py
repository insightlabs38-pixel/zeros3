import pathlib,sys,subprocess,difflib
p=pathlib.Path(sys.argv[1]);s=p.read_text()
assert subprocess.check_output(['git','hash-object',str(p)],text=True).strip()=='1baf52aba7b0f17a40d9b176629462465becff13'
a=s.index('func repMDunplane(');b=s.index('// Port source: zeros3-z3/repz3/kinds/model.go\n// ModelOp',a)
stock=s[a:b].replace('repMDunplane','stockUnplane3637').replace('repMDPlaneChunks','stockPlaneChunks3637')
pathlib.Path('studies/3637/stock_oracle_test.go').write_text(subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input='package main\n'+stock,text=True))
body=s[a:b]
a1='''	if w == 1 {
		copy(dst, src)
		return
	}
	for p := 0; p < w; p++ {'''
b1='''	if w == 1 {
		copy(dst, src)
		return
	}
	switch w {
	case 2:
		a,b:=src[:e],src[e:2*e]
		for i:=range a {dst[2*i],dst[2*i+1]=a[i],b[i]}
		return
	case 4:
		a,b,c,d:=src[:e],src[e:2*e],src[2*e:3*e],src[3*e:4*e]
		for i:=range a {k:=4*i;dst[k],dst[k+1],dst[k+2],dst[k+3]=a[i],b[i],c[i],d[i]}
		return
	}
	for p := 0; p < w; p++ {'''
assert body.count(a1)==1;body=body.replace(a1,b1)
a1='''		for p := 0; p < w; p++ {
			col := dst[p*ne : (p+1)*ne]'''
b1='''		switch w {
		case 2:
			a,b:=dst[:ne],dst[ne:2*ne]
			i:=0
			for ;i+4<=ne;i+=4{
				q:=binary.LittleEndian.Uint64(src[2*i:])
				binary.LittleEndian.PutUint32(a[i:],repMDcollectBytes(q))
				binary.LittleEndian.PutUint32(b[i:],repMDcollectBytes(q>>8))
			}
			for ;i<ne;i++{a[i],b[i]=src[2*i],src[2*i+1]}
			continue
		case 4:
			a,b,c,d:=dst[:ne],dst[ne:2*ne],dst[2*ne:3*ne],dst[3*ne:4*ne]
			for i:=range a{k:=4*i;a[i],b[i],c[i],d[i]=src[k],src[k+1],src[k+2],src[k+3]}
			continue
		}
		for p := 0; p < w; p++ {
			col := dst[p*ne : (p+1)*ne]'''
assert body.count(a1)==1;body=body.replace(a1,b1)
body+='''// repMDcollectBytes gathers the low byte of four native-width words.
func repMDcollectBytes(v uint64) uint32 {
	v &= 0x00ff00ff00ff00ff
	v = (v | v>>8) & 0x0000ffff0000ffff
	return uint32(v | v>>16)
}

'''
s2=s[:a]+body+s[b:]
s2=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s2,text=True)
pathlib.Path('studies/3637/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),s2.splitlines(True),'a/zeros3.go','b/zeros3.go')))
