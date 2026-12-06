#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
m=set(sys.argv[3].split(','))
a=s.index('type packWindows struct {')
b=s.index('// readAt reads n bytes at off',a)
g=s[a:b]
if 'retain' in m:g=g.replace('wins []packWin','wins []packWin\n\tresident int')
if 'exact' in m or 'cover' in m:g=g.replace('wins []packWin','wins []packWin\n\tloading []*packWinFlight')
a0=g.index('// get returns');g=g[:a0]+'''// packWindowLoad reads a complete request out of its fetched window, retaining the
// original short-read behavior at EOF.
func packWindowLoad(path string, start, end, need int64) ([]byte, error) {
	f, err := openPack(path)
	if err != nil { return nil, err }
	defer f.Close()
	buf := make([]byte, end-start)
	k, err := f.ReadAt(buf, start)
	if int64(k) < need-start {
		if err == nil || err == io.EOF { err = io.ErrUnexpectedEOF }
		return nil, err
	}
	return buf[:k], nil
}

func (w *packWindows) windowHit(path string, off, end int64) []byte {
	for _, x := range w.wins {
		if x.path == path && off >= x.off && end <= x.off+int64(len(x.data)) {
			w.Hits++
			return x.data[off-x.off : end-x.off]
		}
	}
	return nil
}

func (w *packWindows) fetched(buf []byte) {
	// Called with the windows mutex held.
	w.Reads++
	w.Bytes += int64(len(buf))
	if w.tr != nil {
		w.tr.WinReads.Add(1)
		w.tr.WinBytes.Add(int64(len(buf)))
	}
}
'''
if 'retain' in m:
    g+='''

// remember caps retained backing capacity and clears every discarded pointer.
// A caller may still own a matched slice; the buffer is never pooled.
func (w *packWindows) remember(x packWin) {
	const maxBytes = packWindowBytes * packWindowsMax
	if cap(x.data) > maxBytes { return }
	end := x.off + int64(len(x.data))
	for _, a := range w.wins {
		if x.path == a.path && x.off >= a.off && end <= a.off+int64(len(a.data)) { return }
	}
	prev := w.wins
	keep := prev[:0]
	for _, a := range prev {
		if x.path == a.path && a.off >= x.off && a.off+int64(len(a.data)) <= end {
			w.resident -= cap(a.data)
		} else {
			keep = append(keep, a)
		}
	}
	clear(prev[len(keep):])
	trim := 0
	for trim < len(keep) && (len(keep)-trim >= packWindowsMax || w.resident+cap(x.data) > maxBytes) {
		w.resident -= cap(keep[trim].data)
		trim++
	}
	left := copy(keep, keep[trim:])
	clear(keep[left:])
	w.wins = append(keep[:left], x)
	w.resident += cap(x.data)
}
'''
else:
    g+='''

func (w *packWindows) remember(x packWin) {
	if len(w.wins) >= packWindowsMax { w.wins = w.wins[1:] }
	w.wins = append(w.wins, x)
}
'''
if 'exact' in m or 'cover' in m:
    over='''f.path == path && f.start == start && f.end == end''' if 'exact'in m else '''f.path == path && f.start <= off && f.end >= need'''
    if 'ratio' in m:over+=' && f.end-f.start <= 2*(end-start)'
    g+='''

type packWinFlight struct {
	path string
	start, end int64
	done chan struct{}
	data []byte
}

func (w *packWindows) awaitWindow(path string, off, need, start, end int64) (wait, own *packWinFlight) {
	for _, f := range w.loading {
		if '''+over+''' { return f, nil }
	}
	if len(w.loading) >= packWindowsMax { return nil, nil }
	f := &packWinFlight{path:path, start:start, end:end, done:make(chan struct{})}
	w.loading = append(w.loading, f)
	return nil, f
}

func (w *packWindows) windowDone(f *packWinFlight, buf []byte) {
	if f == nil { return }
	for i, p := range w.loading {
		if p != f { continue }
		w.loading[i] = w.loading[len(w.loading)-1]
		w.loading[len(w.loading)-1] = nil
		w.loading = w.loading[:len(w.loading)-1]
		break
	}
	f.data = buf
	close(f.done)
}
'''
g+='''

// get returns n bytes of the pack file at path from off.
func (w *packWindows) get(path string, off, n int64) ([]byte, error) {
	need := off+n
	w.mu.Lock()
	if b := w.windowHit(path, off, need); b != nil { w.mu.Unlock(); return b, nil }
	start := off &^ (packWindowBytes - 1)
	end := max(start+packWindowBytes, need)
'''
if 'bypass' in m:
    g+='''	if n > packWindowBytes {
		w.mu.Unlock()
		b,err:=packWindowLoad(path,off,need,need)
		if err==nil{w.mu.Lock();w.fetched(b);w.mu.Unlock()}
		return b,err
	}
'''
if 'exact'in m or 'cover' in m:
    g+='''	wait, own := w.awaitWindow(path, off, need, start, end)
	w.mu.Unlock()
	if wait != nil {
		<-wait.done
		if b := wait.data; b != nil && need-wait.start <= int64(len(b)) {
			w.mu.Lock();w.Hits++;w.mu.Unlock()
			return b[off-wait.start:need-wait.start],nil
		}
		// A partial or unsuccessful owner may not speak for our range.
		// Retry independently with exactly the historic read geometry.
	}
	buf, err := packWindowLoad(path,start,end,need)
	w.mu.Lock()
	if err == nil {
		w.fetched(buf);w.remember(packWin{path,start,buf})
	}
	w.windowDone(own,buf)
	w.mu.Unlock()
'''
else:
    g+='''	w.mu.Unlock()
	buf, err := packWindowLoad(path,start,end,need)
	if err == nil {
		w.mu.Lock();w.fetched(buf);w.remember(packWin{path,start,buf});w.mu.Unlock()
	}
'''
g+='''	if err != nil { return nil, err }
	return buf[off-start:need-start],nil
}

'''
Path(sys.argv[2]).write_text(s[:a]+g+s[b:])
