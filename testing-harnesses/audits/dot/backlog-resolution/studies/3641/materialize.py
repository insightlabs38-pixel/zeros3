import pathlib,sys,subprocess,difflib
p=pathlib.Path(sys.argv[1]);s=p.read_text();assert subprocess.check_output(['git','hash-object',str(p)],text=True).strip()=='1baf52aba7b0f17a40d9b176629462465becff13';out=s
changes=[('''func repPQOpen(r io.ReaderAt, size int64, lim repPQLimits) (*repPQFile, error) {
	lim = lim.norm()''','''func repPQOpen(r io.ReaderAt, size int64, lim repPQLimits) (*repPQFile, error) {
    return repPQOpenAfter(r,size,lim,nil)
}

// repPQOpenAfter always takes the ordinary fresh source observations. Only
// a private, already validated identical metadata parse may be reused.
func repPQOpenAfter(r io.ReaderAt, size int64, lim repPQLimits, prior *repPQFile) (*repPQFile,error){
	lim = lim.norm()'''),('''	f := &repPQFile{Size: size, FooterOff: size - 8 - fl, FooterLen: int(fl), Raw: raw, lim: lim}''','''	if prior!=nil && prior.Size==size && prior.FooterOff==size-8-fl && prior.FooterLen==int(fl) && prior.lim==lim && bytes.Equal(prior.Raw,raw){return prior,nil}
	f := &repPQFile{Size: size, FooterOff: size - 8 - fl, FooterLen: int(fl), Raw: raw, lim: lim}'''),('''func repPQEncode(r io.ReaderAt, size int64, opt repPQOptions, emit repPQEmit) ([]byte, repPQSizes, repPQStats, error) {
	opt.norm()''','''func repPQEncode(r io.ReaderAt, size int64, opt repPQOptions, emit repPQEmit) ([]byte, repPQSizes, repPQStats, error) {
    return repPQEncodeAfter(r,size,opt,emit,nil)
}

func repPQEncodeAfter(r io.ReaderAt,size int64,opt repPQOptions,emit repPQEmit,prior *repPQFile)([]byte,repPQSizes,repPQStats,error){
	opt.norm()'''),('''f, err := repPQOpen(r, size, opt.Limits)''','''f, err := repPQOpenAfter(r, size, opt.Limits, prior)'''),('''raw, _, _, err := repPQEncode(src, size, repPQOptions{Limits: lim, Target: target}, emit)''','''raw, _, _, err := repPQEncodeAfter(src, size, repPQOptions{Limits: lim, Target: target}, emit,f)''')]
for a,b in changes:assert out.count(a)==1,a;out=out.replace(a,b)
gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt';out=subprocess.check_output([gofmt],input=out,text=True);pathlib.Path('studies/3641/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),out.splitlines(True),'a/zeros3.go','b/zeros3.go')));a=s.index('func repPQOpen(');b=s.index('// Port source: zeros3-z3/parquetz3/meta.go\ntype repPQschemaElem',a);old=s[a:b].replace('func repPQOpen(', 'func stockPQOpen3641(');pathlib.Path('studies/3641/stock_oracle_test.go').write_text(subprocess.check_output([gofmt],input='package main\nimport("io";"encoding/binary")\n'+old,text=True))
