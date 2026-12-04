from pathlib import Path
import sys

src=Path(sys.argv[1]).read_text()
modes=set(sys.argv[3].split(','))
def patch(func, old, new):
    global src
    lo=src.index(func)
    hi=src.index('\nfunc ',lo+1) if '\nfunc ' in src[lo+1:] else len(src)
    span=src[lo:hi]
    if old not in span:
        raise ValueError((func,old))
    src=src[:lo]+span.replace(old,new)+src[hi:]
def swap(old,new):
    global src
    assert src.count(old)==1, (old,src.count(old))
    src=src.replace(old,new)
if 'upload-prefix' in modes:
    fn='func (rs *remoteStore) abortStaleUploads'
    patch(fn,'q := url.Values{"uploads": {""}, "prefix": {rs.fullKey("")}}','root := rs.keyRoot()\n\tq := url.Values{"uploads": {""}, "prefix": {root}}')
    patch(fn,'strings.CutPrefix(up.Key, rs.keyRoot())','strings.CutPrefix(up.Key, root)')
if 'remote-sum' in modes:
    fn='func (s *Store) remoteStatus'
    patch(fn,'objects[b.side.Key] = b.side.ObjectSize','objectBytes += b.side.ObjectSize - objects[b.side.Key]\n\t\t\tobjects[b.side.Key] = b.side.ObjectSize')
    patch(fn,'\n\tfor _, n := range objects {\n\t\tobjectBytes += n\n\t}','')
if 'remote-dir' in modes:
    fn='func (s *Store) remoteStatus'
    patch(fn,'''if ents, err := os.ReadDir(tierPackDir(s.root, tierCold)); err == nil {
		for _, e := range ents {
			if strings.HasSuffix(e.Name(), remoteRetiredSuffix) {
				res.Retired++
			}
		}
	}''','res.Retired = countRemoteRetired(tierPackDir(s.root, tierCold))')
    swap('const (\n\thookRemoteBeforeUpload','''// countRemoteRetired does not need sorted entries or FileInfos. Like
// os.ReadDir's caller before, a failed listing contributes no count.
func countRemoteRetired(path string) int {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()
	count := 0
	for {
		names, err := f.Readdirnames(128)
		for _, name := range names {
			if strings.HasSuffix(name, remoteRetiredSuffix) {
				count++
			}
		}
		if err == io.EOF {
			return count
		}
		if err != nil {
			return 0
		}
	}
}

const (
	hookRemoteBeforeUpload''')
if 'range-dec' in modes:
    fn='func parseRangeSpec'
    for v in ['startStr','endStr']:
        patch(fn, 'strconv.ParseInt('+v+', 10, 64)', 'parseRangeDecimal('+v+')')
    swap('func parseRangeSpec(','''// parseRangeDecimal skips general radix handling for short unsigned
// decimal values and falls back for signed or full-width inputs.
func parseRangeDecimal(s string) (int64, error) {
	if 0 < len(s) && len(s) <= 18 {
		var n int64
		for i := range len(s) {
			b := s[i] - '0'
			if b > 9 {
				return strconv.ParseInt(s, 10, 64)
			}
			n = n*10 + int64(b)
		}
		return n, nil
	}
	return strconv.ParseInt(s, 10, 64)
}

func parseRangeSpec(''')
if 'door-mask' in modes:
    for fn in ['func (c *chunkCache) repeat','func (c *chunkCache) offer']:
        patch(fn,'(fp>>5)%uint64(len(sh.door))','(fp>>5)&uint64(len(sh.door)-1)')
if 'skip-copy' in modes:
    fn='func (c *chunkCache) offer'
    patch(fn,'cp := bytes.Clone(data)','''cost := int64(len(data)) + 128
	var cp []byte
	if cost <= sh.cap {
		cp = bytes.Clone(data)
	}''')
    patch(fn,'int64(len(cp))+128, sh.gen','cost, sh.gen')
if 'pipe-q' in modes:
    fn='func (p *pipeReader) next'
    patch(fn,'p.cur, p.queue, p.curK = p.queue[0], p.queue[1:], 0','''p.cur, p.curK = p.queue[0], 0
			n := copy(p.queue, p.queue[1:])
			p.queue[n] = nil
			p.queue = p.queue[:n]''')
if 'pipe-one' in modes:
    swap('errs     []error\n}', 'errs     []error\n\tsingleData []byte\n\tsingleErr error\n\tsingleReady bool\n}')
    fn='func (p *pipeReader) fill'
    patch(fn,'\n\t\t} else {\n\t\t\tt.sums = [][32]byte{p.m.sum(i)}\n\t\t}', '\n\t\t}')
    fn='func (p *pipeReader) run'
    patch(fn,'''data, err := p.s.casRead(t.sums[0])
		t.data, t.errs = [][]byte{data}, []error{err}''','''t.singleData, t.singleErr = p.s.casRead(p.m.sum(t.first))
		t.singleReady = true''')
    fn='func (p *pipeReader) next'
    patch(fn,'if k < len(p.cur.data) {','''if p.cur.locs == nil && p.cur.singleReady {
			data, err = p.cur.singleData, p.cur.singleErr
		} else if k < len(p.cur.data) {''')
if 'stream-write' in modes:
    fn='func encodeNativeStreamPlan'
    patch(fn,'head = make([]byte, nativeStreamHeader+len(records)*nativeStreamRecordSize)','''n := nativeStreamHeader + len(records)*nativeStreamRecordSize
	buf := make([]byte, n+nativeStreamEnd)
	head, end = buf[:n:n], buf[n:]''')
    patch(fn,'end = append([]byte("ZEND"), digest[:]...)','copy(end, "ZEND")\n\tcopy(end[4:], digest[:])')
if 'small-wait' in modes:
    fn='func (f *nativeStreamFlights) await'
    patch(fn,'''want := make(map[[32]byte]bool, len(sums))
	for _, sum := range sums {
		want[sum] = true
	}''','''var contains func([32]byte) bool
	if len(sums) <= 4 {
		contains = func(sum [32]byte) bool { return slices.Contains(sums, sum) }
	} else {
		want := make(map[[32]byte]bool, len(sums))
		for _, sum := range sums {
			want[sum] = true
		}
		contains = func(sum [32]byte) bool { return want[sum] }
	}''')
    patch(fn,'return want[record.sum]','return contains(record.sum)')
if 'small-wait-direct' in modes:
    fn='func (f *nativeStreamFlights) await'
    patch(fn,'''want := make(map[[32]byte]bool, len(sums))
	for _, sum := range sums {
		want[sum] = true
	}
	var waits []chan struct{}
	for done, records := range f.active {
		if slices.ContainsFunc(records, func(record nativeStreamRecord) bool { return want[record.sum] }) {
			waits = append(waits, done)
		}
	}''','''var waits []chan struct{}
	if len(sums) <= 4 {
		for done, records := range f.active {
			for _, record := range records {
				if slices.Contains(sums, record.sum) {
					waits = append(waits, done)
					break
				}
			}
		}
	} else {
		want := make(map[[32]byte]bool, len(sums))
		for _, sum := range sums {
			want[sum] = true
		}
		for done, records := range f.active {
			if slices.ContainsFunc(records, func(record nativeStreamRecord) bool { return want[record.sum] }) {
				waits = append(waits, done)
			}
		}
	}''')
if 'batch-query' in modes:
    fn='func (srv *Server) handleNativeBatch'
    patch(fn,'query := url.Values{"bucket": {item.Bucket}, "key": {item.Key}, "retained-version": {item.RetainedVersion}}\n\t\t\tvar captured nativeBatchWriter\n\t\t\tsrv.handleSyncDescribeObject(&captured, &http.Request{URL: &url.URL{RawQuery: query.Encode()}})',
          'var captured nativeBatchWriter\n\t\t\tsrv.writeSyncObjectDescriptor(&captured, item.Bucket, item.Key, item.RetainedVersion, false, false)')
    fn='func (srv *Server) handleSyncDescribeObject'
    patch(fn,'bucket := r.URL.Query().Get("bucket")\n\tkey := r.URL.Query().Get("key")\n\tversion := r.URL.Query().Get("retained-version")','q := r.URL.Query()\n\tsrv.writeSyncObjectDescriptor(w, q.Get("bucket"), q.Get("key"), q.Get("retained-version"), q.Get("closure") == "1", q.Get("closure-bases") == "1")\n}\n\nfunc (srv *Server) writeSyncObjectDescriptor(w http.ResponseWriter, bucket, key, version string, wantComponents, wantBases bool) {')
    patch('func (srv *Server) writeSyncObjectDescriptor','\n\twantComponents := r.URL.Query().Get("closure") == "1"','')
    patch('func (srv *Server) writeSyncObjectDescriptor','r.URL.Query().Get("closure-bases") == "1"','wantBases')
Path(sys.argv[2]).write_text(src)
