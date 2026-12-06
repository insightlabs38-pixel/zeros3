from pathlib import Path
p=Path('work/zeros3.go')
s=p.read_text()
pos=s.index('func loadPackInventoryAfter')
end=s.index('// packIndexWorker parses',pos)
f=s[pos:end]
a=f.index('\tparallelFor(len(files)')
b=f.index('\tst := &packState{}')
f=f[:a]+'''	var recs []locRec
	infos := make([]packInfo, len(files))
	type loaded struct {
		lo, hi int
		err error
		rows []locRec // only used by the worker-slab alternative
	}
	out := make([]loaded, len(files))
	workers := maintWorkers()
	switch lr125Mode {
	case 0:
		parallelFor(len(files), workers, 16, func(i int) { files[i].hint = packRecordHint(files[i].path) })
		hint := 0
		for i := range files {
			files[i].base = hint
			hint += files[i].hint
		}
		if hint >= math.MaxUint32 {
			return nil, errors.New("pack locator is full: too many packed records")
		}
		recs = make([]locRec, hint)
		parallelForState(len(files), workers, 4, func() *packIndexWorker { return &packIndexWorker{} }, func(*packIndexWorker) {}, func(w *packIndexWorker, i int) {
			f, l := &files[i], &out[i]
			infos[i], l.lo, l.hi, l.err = w.load(f.path, recs[f.base:f.base+f.hint], uint32(i), f.t)
		})
	case -1:
		type slabWorker struct { packIndexWorker; slab []locRec }
		parallelForState(len(files), workers, 4, func() *slabWorker { return &slabWorker{} }, func(*slabWorker) {}, func(w *slabWorker, i int) {
			f, l := &files[i], &out[i]
			infos[i], l.lo, l.hi, l.err = w.load(f.path, nil, uint32(i), f.t)
			if l.err != nil { return }
			if cap(w.slab) < len(w.tmp) { w.slab = make([]locRec, max(128, len(w.tmp))) }
			copy(w.slab, w.tmp)
			l.rows = w.slab[:len(w.tmp):len(w.tmp)]
			w.slab = w.slab[len(w.tmp):]
		})
		n := 0
		for i := range files {
			files[i].base = n
			n += len(out[i].rows)
		}
		if n >= math.MaxUint32 {
			return nil, errors.New("pack locator is full: too many packed records")
		}
		recs = make([]locRec, n)
		for i := range files { copy(recs[files[i].base:], out[i].rows); out[i].rows = nil }
	default:
		type opened struct { p *packFile; size int64 }
		g := make([]opened, min(lr125Mode, len(files)))
		ws := make([]packIndexWorker, workers)
		for base := 0; base < len(files); base += len(g) {
			m := min(len(g), len(files)-base)
			parallelFor(m, workers, 4, func(j int) {
				f, l := &files[base+j], &out[base+j]
				p, err := openPack(f.path)
				if err != nil { l.err = err; return }
				size, err := p.Seek(0, io.SeekEnd)
				if err != nil { p.Close(); l.err = err; return }
				g[j] = opened{p, size}
				f.hint = lr125Hint(p, size)
			})
			hint := len(recs)
			for i := base; i < base+m; i++ { files[i].base = hint; hint += files[i].hint }
			if hint >= math.MaxUint32 {
				for j := 0; j < m; j++ { if g[j].p != nil { g[j].p.Close() } }
				return nil, errors.New("pack locator is full: too many packed records")
			}
			if hint > cap(recs) {
				q := make([]locRec, hint, max(hint, cap(recs)*2))
				copy(q, recs)
				recs = q
			} else { recs = recs[:hint] }
			var wi atomic.Uint32
			parallelForState(m, workers, 4, func() *packIndexWorker { return &ws[wi.Add(1)-1] }, func(*packIndexWorker){}, func(w *packIndexWorker, j int) {
				i := base+j
				f, l, o := &files[i], &out[i], &g[j]
				if o.p == nil { return }
				infos[i], l.lo, l.hi, l.err = w.lr125LoadOpened(f.path, o.p, o.size, recs[f.base:f.base+f.hint], uint32(i), f.t)
				o.p.Close()
				*o = opened{}
			})
		}
	}
'''+f[b:]
s=s[:pos]+f+s[end:]
a=s.index('\tif sizeErr ',s.index('func packRecordHint')) if False else s.index('\tif err != nil || size <',s.index('func packRecordHint'))
s=s[:a]+s[a:].replace('if err != nil || size <', '''if err != nil { return 0 }
	return lr125Hint(f, size)
}

var lr125Mode = 0 // test lab only

func lr125Hint(f *packFile, size int64) int {
	if size <''',1)
a=s.index('\tif w.br == nil {',s.index('func (w *packIndexWorker) load('))
s=s[:a]+'''	return w.lr125LoadOpened(path, f, size, dst, idx, t)
}

func (w *packIndexWorker) lr125LoadOpened(path string, f *packFile, size int64, dst []locRec, idx uint32, t tier) (packInfo, int, int, error) {
'''+s[a:]
a=s.index('\tif out == nil {',s.index('info.id = name',a))
s=s[:a]+s[a:].replace('if out == nil {','if out == nil && lr125Mode != -1 {',1)
p.write_text(s)
s=p.read_text()
a=s.index('func loadPackInventoryAfter')
s=s[:a]+s[a:].replace('case 0:', 'case 0, -2, -3, -4:',1)
a=s.index('type packIndexWorker struct')
s=s[:a]+s[a:].replace('br   *bufio.Reader','br   *bufio.Reader\n\tlr125Small []byte',1)
a=s.index('func (w *packIndexWorker) lr125LoadOpened')
s=s[:a]+s[a:].replace('''	if w.br == nil {
		w.br = bufio.NewReaderSize(nil, 256<<10)
	}''','''	if w.br == nil {
		n := 256<<10
		if lr125Mode == -2 || lr125Mode == -4 { n = 8<<10 }
		w.br = bufio.NewReaderSize(nil, n)
	}
	var src io.ReaderAt = f
	if (lr125Mode == -3 || lr125Mode == -4) && f.body == nil && size >= packHeaderSize+packFooterSize && size <= 4096 {
		if cap(w.lr125Small) == 0 { w.lr125Small = make([]byte, 4096) }
		small := w.lr125Small[:size]
		if _, err := f.ReadAt(small, 0); err == nil { src = bytes.NewReader(small) }
	}''',1).replace('scanPackLayout(f, size, w.br','scanPackLayout(src, size, w.br',1)
p.write_text(s)
s=p.read_text()
a=s.index('func openPackMode(')
s=s[:a]+'''var lr125Count bool
var lr125Open, lr125Pread, lr125PreadB, lr125Seek, lr125Live, lr125FDHigh atomic.Int64

func (f *packFile) Close() error {
	if lr125Count { lr125Live.Add(-1) }
	return f.File.Close()
}

'''+s[a:]
a=s.index('return &packFile{File: f, body: remoteBodyAt(path), cached: cached}, nil')
s=s[:a]+'''if lr125Count {
		lr125Open.Add(1)
		n:=lr125Live.Add(1)
		for v:=lr125FDHigh.Load(); v < n && !lr125FDHigh.CompareAndSwap(v,n); v=lr125FDHigh.Load() {}
	}
	'''+s[a:]
a=s.index('func (f *packFile) ReadAt(')
b=s.index('\n\tif f.body',a)
s=s[:b]+'''
	if lr125Count { lr125Pread.Add(1); lr125PreadB.Add(int64(len(p))) }'''+s[b:]
a=s.index('func (f *packFile) Seek(')
b=s.index('\n\tif f.body',a)
s=s[:b]+'''
	if lr125Count { lr125Seek.Add(1) }'''+s[b:]
p.write_text(s)
