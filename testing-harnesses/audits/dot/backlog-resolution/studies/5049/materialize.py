import pathlib,sys,difflib,hashlib,subprocess,os
p=pathlib.Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='6f5741f0d18cad7c1c7cc4a8ace186d51525c23b'
old=s=b.decode()
def rep(a,b):
 global s
 assert s.count(a)==1,(a[:100],s.count(a));s=s.replace(a,b)
rep('rawPath, rawQuery := splitRawRequestURI(r.RequestURI)\n\tif srv.store.backgroundYield','rawPath, rawQuery := splitRawRequestURI(r.RequestURI)\n\tnativeOriginal := strings.HasPrefix(rawPath, "/_zeros3/")\n\tif srv.store.backgroundYield')
rep('''	if rawPath == zeros3OwnerPath {
		srv.handleOwner''','''	// The owner route can expose an ordinary S3 path. Count it once, after
	// routing, and count explicit native foreground data operations separately.
	if nativeOriginal {
		if !strings.HasPrefix(rawPath, "/_zeros3/") {
			defer srv.store.lender.s3()()
		} else if lendNativeForeground(r.Method, rawPath) {
			defer srv.store.lender.native()()
		}
	}
	if rawPath == zeros3OwnerPath {
		srv.handleOwner''')
rep('''func (d *nbdLocal) ReadAt(p []byte, off int64) (int, error) {
	d.s.fg.enter()''','''func (d *nbdLocal) ReadAt(p []byte, off int64) (int, error) {
	defer d.s.lender.native()()
	d.s.fg.enter()''')
rep('''func (d *nbdLocal) edit(n int64, fn func() error) error {
	d.s.fg.enter()''','''func (d *nbdLocal) edit(n int64, fn func() error) error {
	defer d.s.lender.native()()
	d.s.fg.enter()''')
rep('func (d *nbdLocal) Close() error {','''func (d *nbdLocal) Flush() error {
	defer d.s.lender.native()()
	return d.VolumeDevice.Flush()
}

func (d *nbdLocal) Extents(off, n int64, max int) ([]VolumeExtent, int64, error) {
	defer d.s.lender.native()()
	return d.VolumeDevice.Extents(off, n, max)
}

func (d *nbdLocal) Close() error {''')
rep('Busy       uint64 `json:"declined_s3"`      // loans not made: S3 requests were served','Busy       uint64 `json:"declined_s3"`      // loans not made: S3 requests were served\n\tNativeBusy uint64 `json:"declined_native,omitempty"` // loans not made: native foreground work')
rep('lendQuiet     = 100 * time.Millisecond // since the last S3 request began','lendQuiet     = 100 * time.Millisecond // since the last foreground request began')
rep('inflight atomic.Int64 // S3 requests','''nativeInflight atomic.Int64
	nativeLast     atomic.Int64
	nativeBusy     uint64 // under mu
	inflight atomic.Int64 // S3 requests''')
rep('func (l *coreLender) init() {','''// lendNativeForeground is deliberately a list of interactive data operations;
// an export or patch must not suppress its own loans, and a long feed wait
// is not CPU demand.
func lendNativeForeground(method, rawPath string) bool {
	switch method + " " + rawPath {
	case "GET " + zeros3VolumePrefix + "read", "GET " + zeros3VolumePrefix + "extents",
		"PUT " + zeros3VolumePrefix + "write", "POST " + zeros3VolumePrefix + "zero", "POST " + zeros3VolumePrefix + "discard",
		"POST " + zeros3VolumePrefix + "resize", "POST " + zeros3VolumePrefix + "flush", "POST " + zeros3VolumePrefix + "publish",
		"GET " + zeros3TreePrefix + "stat", "GET " + zeros3TreePrefix + "ls", "POST " + zeros3TreePrefix + "apply", "POST " + zeros3TreePrefix + "merge",
		"GET " + zeros3RecordsPrefix + "get", "GET " + zeros3RecordsPrefix + "scan", "POST " + zeros3RecordsPrefix + "batch", "POST " + zeros3TransactionPath:
		return true
	}
	return false
}

func (l *coreLender) native() func() {
	l.nativeInflight.Add(1)
	l.nativeLast.Store(time.Now().UnixNano())
	return func() { l.nativeInflight.Add(-1) }
}

func (l *coreLender) init() {''')
rep('''		l.busy++
		return nil, false
	}
	l.sample(now)''','''		l.busy++
		return nil, false
	}
	if l.nativeInflight.Load() > 0 || now.UnixNano()-l.nativeLast.Load() < int64(lendQuiet) {
		l.nativeBusy++
		return nil, false
	}
	l.sample(now)''')
rep('Granted: l.granted, Busy: l.busy, Declined: l.declined, Short: l.short','Granted: l.granted, Busy: l.busy, NativeBusy: l.nativeBusy, Declined: l.declined, Short: l.short')
s=subprocess.run([os.environ.get('GOFMT','gofmt')],input=s,text=True,capture_output=True,check=True).stdout
print(''.join(difflib.unified_diff(old.splitlines(keepends=True),s.splitlines(keepends=True),'a/zeros3.go','b/zeros3.go')),end='')
