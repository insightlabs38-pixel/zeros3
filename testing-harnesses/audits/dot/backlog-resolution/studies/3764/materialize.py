import pathlib,sys,difflib,subprocess
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text()
a=old.index('func (w *VolumeWriter) ReadAt(');b=old.index('// WriteAt stages',a);f=old[a:b]
stock=f.replace('func (w *VolumeWriter) ReadAt(','func (w *VolumeWriter) readAtStock3764(',1)
p.joinpath('stock_oracle_test.go').write_text('package main\nimport "io"\n'+stock)
anchor='''	if err := w.readStored(p, off); err != nil {
		return 0, err
	}
	bl := w.view.geo.blockLog'''
assert f.count(anchor)==1
new='''	bl := w.view.geo.blockLog
	first, last := uint64(off >> bl), w.view.geo.blocks(off+int64(len(p)))
	// Staged blocks are complete owned bytes (partial writes load their
	// prior bytes before entering dirty). Like VolumeSession.read, a
	// wholly staged read has no dependency on superseded base bytes.
	// Keep the incumbent read and error path for any uncovered byte.
	covered := len(p) != 0 && len(w.dirty) != 0
	if covered {
		for b := first; b < last; b++ {
			if w.dirty[b] == nil {
				covered = false
				break
			}
		}
	}
	if !covered {
		if err := w.readStored(p, off); err != nil {
			return 0, err
		}
	}'''
f=f.replace(anchor,new,1)
# Reuse exact precomputed first/last bounds for the existing overlay loop.
f=f.replace('for b := uint64(off >> bl); b < w.view.geo.blocks(off+int64(len(p))); b++ {','for b := first; b < last; b++ {',1)
s=old[:a]+f+old[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
