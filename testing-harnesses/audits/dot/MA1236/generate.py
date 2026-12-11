from pathlib import Path
p=Path(__file__).resolve().parent/'src/zeros3.go'
s=p.read_text()
def replace(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
replace('remoteScanBufs sync.Pool    // *[]byte of cap remoteScanWindow',
'''remoteScanBufs sync.Pool    // *[]byte of cap remoteScanWindow
 remoteScanClippedBufs [3]sync.Pool // 128 KiB, 512 KiB, 2 MiB''')
replace('buf    *[]byte\n\terr    error','buf    *[]byte\n pool *sync.Pool // nil for the adjustable full-window pool\n err    error')
pos='// startWindow fetches [off, off+remoteScanWindow)'
assert s.count(pos)==1
s=s.replace(pos,'''// clipScanBuffer affects leased slab capacity, not charge or the GET range.
func clipScanBuffer(size, win int64) (int64, *sync.Pool) {
 for i, capBytes := range [...]int64{128<<10, 512<<10, 2<<20} {
  if size <= capBytes && capBytes < win {
   return capBytes, &remoteScanClippedBufs[i]
  }
 }
 return win, nil
}

'''+pos,1)
replace('''	buf, _ := remoteScanBufs.Get().(*[]byte)
	if buf == nil || int64(cap(*buf)) != win {
		b := make([]byte, win)
		buf = &b
	}''','''	capBytes, clipped := clipScanBuffer(size, win)
 pool := clipped
 if pool == nil {
  pool = &remoteScanBufs
 }
 buf, _ := pool.Get().(*[]byte)
 if buf == nil || int64(cap(*buf)) != capBytes {
  b := make([]byte, capBytes)
  buf = &b
 }''')
replace('buf: buf, done: make(chan struct{}), cancel: cancel}', 'buf: buf, pool: clipped, done: make(chan struct{}), cancel: cancel}')
replace('if int64(cap(*w.buf)) == remoteScanWindow {\n\t\tremoteScanBufs.Put(w.buf)\n\t}', '''if w.pool != nil {
  w.pool.Put(w.buf)
 } else if int64(cap(*w.buf)) == remoteScanWindow {
  remoteScanBufs.Put(w.buf)
 }''')
p.write_text(s)
