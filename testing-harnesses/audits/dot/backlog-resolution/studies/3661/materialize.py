import pathlib,sys,subprocess,difflib
p=pathlib.Path(sys.argv[1]);s=p.read_text();assert subprocess.check_output(['git','hash-object',str(p)],text=True).strip()=='1baf52aba7b0f17a40d9b176629462465becff13';a=s.index('func (w *VolumeWriter) Clone(');b=s.index('// Resize',a);old=s[a:b];needle='''	if err := volCheckClones(parts, src.root, geo, w.size); err != nil {
		return err
	}
	for _, p := range parts {''';new='''	if err := volCheckClones(parts, src.root, geo, w.size); err != nil {
		return err
	}
    if w.tryWholeClone(src,parts){return nil}
	for _, p := range parts {''';assert s.count(needle)==1;out=s.replace(needle,new)+'\n'+pathlib.Path('studies/3661/clone.go.txt').read_text();gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt';out=subprocess.check_output([gofmt],input=out,text=True);pathlib.Path('studies/3661/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),out.splitlines(True),'a/zeros3.go','b/zeros3.go')));pathlib.Path('studies/3661/stock_oracle_test.go').write_text(subprocess.check_output([gofmt],input='package main\n'+old.replace('func (w *VolumeWriter) Clone(', 'func (w *VolumeWriter) stockClone3661('),text=True))
