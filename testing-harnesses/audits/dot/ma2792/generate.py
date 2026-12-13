from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('type packWindows struct {')
b=s.index('// readAt reads n bytes at off of the pack file',a)
v=s[a:b]
v=v.replace('wins []packWin','wins []packWin\n\tpending []*ma2792WindowFlight')
v=v.replace('func (w *packWindows) get(path string, off, n int64) ([]byte, error) {','''var ma2792Flight = os.Getenv("MA2792_WINDOW") == "flight"
var ma2792Quantum = func() int64 {
    if k,e:=strconv.Atoi(os.Getenv("MA2792_QUANTUM")); e==nil {
        switch k {case 4096,16384,65536,131072:return int64(k)}
    }
    return packWindowBytes
}()
var ma2792BeforeWindowRead func()

type ma2792WindowFlight struct {
	path string
	start, end int64
	done chan struct{}
	data []byte
	err error
}

func ma2792WindowRead(path string, start, end int64) ([]byte,error) {
	if ma2792BeforeWindowRead != nil {
		ma2792BeforeWindowRead()
	}
	f, err := openPack(path)
	if err != nil { return nil,err }
	defer f.Close()
	buf := make([]byte,end-start)
	k, err:= f.ReadAt(buf,start)
	return buf[:k],err
}

func ma2792WindowResult(data []byte, err error, lo, hi int64) ([]byte,error) {
	if int64(len(data)) < hi {
		if err == nil || err == io.EOF { err=io.ErrUnexpectedEOF }
		return nil,err
	}
	return data[lo:hi],nil
}

func (w *packWindows) get(path string, off, n int64) ([]byte, error) {''')
a=v.index('\tw.mu.Unlock()\n\tstart := off')
b=v.index('\tif len(w.wins)',a)
v=v[:a]+'''	start := off &^ (ma2792Quantum - 1)
	end := max(start+ma2792Quantum, off+n)
	var flight *ma2792WindowFlight
	if ma2792Flight {
		for _, f := range w.pending {
			if path==f.path && start==f.start && f.end>=end {
				w.mu.Unlock()
				<-f.done
				rec, err := ma2792WindowResult(f.data,f.err,off-start,off+n-start)
				if err==nil {
					w.mu.Lock()
					w.Hits++
					w.mu.Unlock()
				}
				return rec,err
			}
		}
		flight = &ma2792WindowFlight{path:path,start:start,end:end,done:make(chan struct{})}
		w.pending = append(w.pending,flight)
	}
	w.mu.Unlock()
	buf, readErr := ma2792WindowRead(path,start,end)
	result, err := ma2792WindowResult(buf,readErr,off-start,off+n-start)
	w.mu.Lock()
	if flight != nil {
		flight.data, flight.err = buf,readErr
		for i, f := range w.pending {
			if f==flight { w.pending=slices.Delete(w.pending,i,i+1);break }
		}
		close(flight.done)
	}
	if err!=nil {
		w.mu.Unlock()
		return nil,err
	}
	if w.tr != nil {
		w.tr.WinReads.Add(1)
		w.tr.WinBytes.Add(int64(len(buf)))
	}
	w.Reads++
	w.Bytes+=int64(len(buf))
'''+v[b:]
v=v.replace('return buf[off-start : off-start+n], nil','return result, nil')
p=s.index('type packWindows struct {')
q=s.index('// readAt reads n bytes at off of the pack file',p)
v=v.replace('''	var flight *ma2792WindowFlight
	if ma2792Flight {''','''	var flight *ma2792WindowFlight
	if allowFlight {''')
v=v.replace('''([]byte, error) {
	w.mu.Lock()
	for _, x := range w.wins''','''([]byte, error) {
	allowFlight := ma2792Flight
probe:
	w.mu.Lock()
	for _, x := range w.wins''')
v=v.replace('''				return rec,err''','''				if err != nil {
					allowFlight = false
					goto probe
				}
				return rec,nil''')
assert 'goto probe' in v and 'if allowFlight {' in v
Path(dst).write_text(s[:p]+v+s[q:])
