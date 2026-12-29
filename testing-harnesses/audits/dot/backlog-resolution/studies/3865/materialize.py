import pathlib,sys,difflib,subprocess
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();a=old.index('func walkXZStreamsReverse(');b=old.index('\nfunc planXZStreams(',a);stock=old[a:b]
head='''// xzStreamMetaWindow amortizes only runs of small metadata-heavy members. It
// grows after repeated observed benefit and stops on ordinary/larger members.
// Speculative reads never turn an unrelated range error into a requested error.
type xzStreamMetaWindow struct {
	ctx context.Context
	source io.ReaderAt
	size, requested, base int64
	streak, window, valid int
	buf []byte
}

func (w *xzStreamMetaWindow) observe(x XZStreamExtent) {
	wire := x.Wire + x.Padding
	cost := w.requested
	w.requested = 0
	if wire > 256 || cost < wire {
		w.streak, w.window, w.valid = 0, 0, 0
		return
	}
	if w.streak < 544 { w.streak++ }
	if w.streak < 32 { return }
	progress := w.streak - 32 + 4
	n := 256
	switch {case progress >= 512: n = 16<<10; case progress >= 128: n = 4<<10; case progress >= 32: n = 1<<10}
	if w.window != n { w.window, w.valid = n, 0 }
}

func (w *xzStreamMetaWindow) ReadAt(p []byte, off int64) (int, error) {
	if e := w.ctx.Err(); e != nil { return 0, e }
	n := int64(len(p))
	if w.requested > math.MaxInt64-n { w.requested = math.MaxInt64 } else { w.requested += n }
	if w.window == 0 || n == 0 || n > int64(w.window)/2 || off < 0 || off > w.size-n {
		return w.source.ReadAt(p, off)
	}
	if w.valid > 0 && off >= w.base && off+n <= w.base+int64(w.valid) {
		return copy(p, w.buf[off-w.base:off-w.base+n]), nil
	}
	end := off+n
	base := max(int64(0), end-int64(w.window))
	size := end-base
	if cap(w.buf) < w.window { w.buf = make([]byte, w.window) }
	w.valid = 0
	got, err := w.source.ReadAt(w.buf[:size], base)
	if e := w.ctx.Err(); e != nil { return 0, e }
	if int64(got) != size || err != nil { return w.source.ReadAt(p, off) }
	w.base, w.valid = base, got
	return copy(p, w.buf[off-base:off-base+n]), nil
}

'''
head=subprocess.check_output(['gofmt'],input=('package main\n\n'+head).encode()).decode().split('package main\n\n',1)[1]+'\n'
f=stock;needle='\tr = xzStreamContextAt{ctx, r}';assert f.count(needle)==1
f=f.replace(needle,'\tmetaWindow := xzStreamMetaWindow{ctx: ctx, source: r, size: size}\n\tr = &metaWindow',1)
a1='''\t\tif e := emit(XZStreamExtent{Offset: start, Wire: end - start, Raw: raw, Blocks: blocks, Padding: pad, Flags: f[9]}); e != nil {\n\t\t\treturn e\n\t\t}\n\t\tcount++'''
b1='''\t\tmember := XZStreamExtent{Offset: start, Wire: end - start, Raw: raw, Blocks: blocks, Padding: pad, Flags: f[9]}\n\t\tif e := emit(member); e != nil {\n\t\t\treturn e\n\t\t}\n\t\tmetaWindow.observe(member)\n\t\tcount++''';assert f.count(a1)==1;f=f.replace(a1,b1,1)
new=old[:a]+head+f+old[b:];p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
# Preserve the exact old reverse parser as a test-only oracle together with the original native checked-stream test.
s=(p.parent/'3824'/'stock_oracle_test.go').read_text().replace('"bytes"','"bufio"\n\t"bytes"\n\t"cmp"').replace('"encoding/json"','"encoding/binary"\n\t"encoding/json"').replace('"io"','"hash/crc32"\n\t"io"\n\t"math"')
p.joinpath('stock_oracle_test.go').write_text(s+'\n'+stock.replace('func walkXZStreamsReverse(','func walkXZStreamsReverseStock3853(',1)+'\n')
# preserve compact and complete concatenated tests, combine declarations under one test file.
r=(p.parent/'3824'/'regression_test.go').read_text().replace('"fmt"','"fmt"\n\t"io"')
q=(p.parent/'3824'/'large_holdout_test.go').read_text();q=q[q.index('type xzCount3775'):]
p.joinpath('large_holdout_test.go').write_text(r+'\n'+q+'\n')
