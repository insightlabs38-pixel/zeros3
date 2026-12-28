from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='''type packWindows struct {
	mu   sync.Mutex
	tr   *packTrace
	wins []packWin'''
b='''type packWindows struct {
	mu   sync.Mutex
	tr   *packTrace
	fds  *packFDCache // foreground only; each miss borrows for exactly its read
	wins []packWin'''
assert s.count(a)==1;s=s.replace(a,b)
a='''	f, err := openPack(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	buf := make([]byte, end-start)
	k, err := f.ReadAt(buf, start)'''
b='''	var f *packFile
	if w.fds != nil {
		d, err := w.fds.get(path)
		if err != nil {
			return nil, err
		}
		defer w.fds.put(d)
		f = d.f
	} else {
		var err error
		f, err = openPack(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
	}
	buf := make([]byte, end-start)
	k, err := f.ReadAt(buf, start)'''
assert s.count(a)==1;s=s.replace(a,b)
a='''		ctx.win = &packWindows{tr: s.packTrace}
	}'''
b='''		ctx.win = &packWindows{tr: s.packTrace}
		if !bg {
			ctx.win.fds = &s.fds
		}
	}'''
assert s.count(a)==1;s=s.replace(a,b);p.write_text(s)
