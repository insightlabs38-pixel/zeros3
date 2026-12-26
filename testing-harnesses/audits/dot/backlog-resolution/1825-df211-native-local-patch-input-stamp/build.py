from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text()
a='''func patchCreateFiles(ctx context.Context, from, to *os.File, opt PatchOptions, out io.Writer) (head []byte, info PatchInfo, err error) {
	m := &patchMaker{opt: opt}'''
b='''func patchCreateFiles(ctx context.Context, from, to *os.File, opt PatchOptions, out io.Writer) (head []byte, info PatchInfo, err error) {
	// The row scan/hash and later matching reads must describe the same
	// local file incarnation. Catch ordinary concurrent input changes
	// before a completed patch is published, without a second full scan.
	type stamp struct {f *os.File; fi fs.FileInfo; exact *diskStamp}
	var inputs []stamp
	for _,f:=range []*os.File{from,to} {
		if f==nil {continue}
		fi,e:=f.Stat()
		if e!=nil{return nil,info,e}
		x,_:=diskStampOf(fi) // include change time/inode wherever supported
		inputs=append(inputs,stamp{f,fi,x})
	}
	m := &patchMaker{opt: opt}'''
assert s.count(a)==1;s=s.replace(a,b)
a='''	head, err = m.run(ctx, &h, out, &info)
	return head, info, err
}

// patchApplyFile'''
b='''	head, err = m.run(ctx, &h, out, &info)
	if err!=nil{return nil,info,err}
	for _,x:=range inputs {
		fi,e:=x.f.Stat();if e!=nil{return nil,info,e}
		y,_:=diskStampOf(fi)
		if !os.SameFile(x.fi,fi)||x.fi.Size()!=fi.Size()||!x.fi.ModTime().Equal(fi.ModTime())||
			x.exact!=nil&&(y==nil||*x.exact!=*y) {
			return nil,info,fmt.Errorf("%s changed while making the patch",x.f.Name())
		}
	}
	return head, info, nil
}

// patchApplyFile'''
assert s.count(a)==1;s=s.replace(a,b)
Path(sys.argv[2]).write_text(s)
subprocess.run(["gofmt","-w",sys.argv[2]],check=True)
