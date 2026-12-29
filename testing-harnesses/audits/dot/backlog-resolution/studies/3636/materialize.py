import pathlib,sys,subprocess,difflib
p=pathlib.Path(sys.argv[1]);s=p.read_text()
assert subprocess.check_output(['git','hash-object',str(p)],text=True).strip()=='1baf52aba7b0f17a40d9b176629462465becff13'
a=s.index('func ncNumcoreFPEEncode(');b=s.index('\nfunc ncNumcore_expShiftMask',a)
stock=s[a:b].replace('ncNumcoreFPEEncode','stockFPEEncode3636').replace('ncNumcoreFPEDecode','stockFPEDecode3636')
pathlib.Path('studies/3636/stock_oracle_test.go').write_text(subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input='package main\nimport "encoding/binary"\n'+stock,text=True))
body=s[a:b]
x='''	for i := 0; i < n; i++ {
		v := ncNumcoreLE(words, w, i)'''
y='''	if d == ncNumcoreDBF16 {
		// BF16 has exactly eight non-exponent bits. The ordinary
		// bit accumulator emits one byte per word in this case.
		for i := 0; i < n; i++ {
			a, b := words[2*i], words[2*i+1]
			e := b<<1 | a>>7
			syms[i] = e
			cnt[e]++
			raw = append(raw,a&127|b&128)
		}
	} else {
	for i := 0; i < n; i++ {
		v := ncNumcoreLE(words, w, i)'''
assert body.count(x)==1;body=body.replace(x,y)
x='''	if nacc > 0 {
		raw = append(raw, byte(acc))
	}
	f := ncNumcore_normFreqs(cnt)'''
y='''	if nacc > 0 {
		raw = append(raw, byte(acc))
	}
	}
	f := ncNumcore_normFreqs(cnt)'''
assert body.count(x)==1;body=body.replace(x,y)
x='''	raw := payload[pos:]
	out := make([]byte, n*w)
	lowMask := uint32(1)<<sh - 1'''
y='''	raw := payload[pos:]
	out := make([]byte, n*w)
	if d==ncNumcoreDBF16{
		for i,r:=range raw{
			e,err:=dec.get(i&1,tab)
			if err!=nil{return nil,err}
			out[2*i],out[2*i+1]=byte(e)<<7|r&127,byte(e>>1)|r&128
		}
		return out,nil
	}
	lowMask := uint32(1)<<sh - 1'''
assert body.count(x)==1;body=body.replace(x,y)
s2=s[:a]+body+s[b:]
s2=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s2,text=True)
pathlib.Path('studies/3636/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),s2.splitlines(True),'a/zeros3.go','b/zeros3.go')))
