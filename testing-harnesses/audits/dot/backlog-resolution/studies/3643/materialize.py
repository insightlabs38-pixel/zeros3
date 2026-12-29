import pathlib,sys,subprocess,difflib
p=pathlib.Path(sys.argv[1]);s=p.read_text();assert subprocess.check_output(['git','hash-object',str(p)],text=True).strip()=='1baf52aba7b0f17a40d9b176629462465becff13';out=s
old='''func (f *repPQFile) Pages(r io.ReaderAt, c *repPQChunk, fn func(p *repPQPage, hdr []byte) error) error {
	off := c.Start
	win := make([]byte, 0, 512)''';new='''func (f *repPQFile) Pages(r io.ReaderAt, c *repPQChunk, fn func(p *repPQPage, hdr []byte) error) error {
    var scratch []byte
    return f.pagesScratch(r,c,fn,&scratch)
}

// pagesScratch is only for a synchronous internal consumer that does not
// retain header slices between calls. Every physical read remains fresh.
func (f *repPQFile) pagesScratch(r io.ReaderAt,c *repPQChunk,fn func(p *repPQPage,hdr []byte)error,scratch *[]byte)error{
	off := c.Start
    win:=*scratch
    if cap(win)<512{win=make([]byte,0,512);*scratch=win}''';assert out.count(old)==1;out=out.replace(old,new)
old='''			if int64(cap(win)) < w {
				win = make([]byte, 0, w)
			}
			win = win[:w]
			if err := repPQreadFull(r, win, off);''';new='''			if int64(cap(win)) < w {
				win = make([]byte, 0, w)
                *scratch=win
			}
			win = win[:w]
			if err := repPQreadFull(r, win, off);''';assert out.count(old)==1;out=out.replace(old,new)
old='''		remaining := size
		pages := 0
		for ri := range f.RowGroups {
			for ci := range f.RowGroups[ri].Chunks {
				err = f.Pages(src, &f.RowGroups[ri].Chunks[ci], func(p *repPQPage, hdr []byte) error {''';new='''		remaining := size
		pages := 0
        var pageScratch []byte
		for ri := range f.RowGroups {
			for ci := range f.RowGroups[ri].Chunks {
				err = f.pagesScratch(src, &f.RowGroups[ri].Chunks[ci], func(p *repPQPage, hdr []byte) error {''';assert out.count(old)==1;out=out.replace(old,new)
old='''					return b.budget.inspect(int64(p.Uncomp))
				})''';new='''					return b.budget.inspect(int64(p.Uncomp))
				}, &pageScratch)''';assert out.count(old)==1;out=out.replace(old,new)
gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt';out=subprocess.check_output([gofmt],input=out,text=True);pathlib.Path('studies/3643/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),out.splitlines(True),'a/zeros3.go','b/zeros3.go')));a=s.index('func (f *repPQFile) Pages(');b=s.index('// Port source: zeros3-z3/parquetz3/meta.go\n// ReadPayload',a);old=s[a:b].replace('func (f *repPQFile) Pages(', 'func (f *repPQFile) stockPages3643(');pathlib.Path('studies/3643/stock_oracle_test.go').write_text(subprocess.check_output([gofmt],input='package main\nimport("io";"errors")\n'+old,text=True))
