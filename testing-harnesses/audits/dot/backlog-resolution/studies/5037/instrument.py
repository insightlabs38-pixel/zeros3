import pathlib,hashlib,sys
p=pathlib.Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='6f5741f0d18cad7c1c7cc4a8ace186d51525c23b'
s=b.decode()
def rep(a,b):
 global s
 assert s.count(a)==1,(a[:90],s.count(a));s=s.replace(a,b)
rep('func (srv *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {','''// Test-only selector for the exact reference. No production change.
var lendNativeProbe5037 bool
func lendNativeForeground5037(method, rawPath string) bool {
 op:=method+" "+rawPath
 switch op {
 case "GET "+zeros3VolumePrefix+"read","GET "+zeros3VolumePrefix+"extents",
 "PUT "+zeros3VolumePrefix+"write","POST "+zeros3VolumePrefix+"zero","POST "+zeros3VolumePrefix+"discard",
 "POST "+zeros3VolumePrefix+"resize","POST "+zeros3VolumePrefix+"flush","POST "+zeros3VolumePrefix+"publish",
 "GET "+zeros3TreePrefix+"stat","GET "+zeros3TreePrefix+"ls","POST "+zeros3TreePrefix+"apply","POST "+zeros3TreePrefix+"merge",
 "GET "+zeros3RecordsPrefix+"get","GET "+zeros3RecordsPrefix+"scan","POST "+zeros3RecordsPrefix+"batch","POST "+zeros3TransactionPath:
  return true
 }
 return false
}
func (srv *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {''')
rep('rawPath, rawQuery := splitRawRequestURI(r.RequestURI)\n\tif srv.store.backgroundYield','rawPath, rawQuery := splitRawRequestURI(r.RequestURI)\n\tnativeOriginal5037 := strings.HasPrefix(rawPath, "/_zeros3/")\n\tif srv.store.backgroundYield')
rep('''	if rawPath == zeros3OwnerPath {
		srv.handleOwner''','''	if lendNativeProbe5037 && nativeOriginal5037 {
		if !strings.HasPrefix(rawPath, "/_zeros3/") {
			defer srv.store.lender.s3()()
		} else if lendNativeForeground5037(r.Method,rawPath) {
			defer srv.store.lender.native5037()()
		}
	}
	if rawPath == zeros3OwnerPath {
		srv.handleOwner''')
rep('inflight atomic.Int64 // S3 requests','nativeInflight5037 atomic.Int64\n\tnativeLast5037 atomic.Int64\n\tnativeBusy5037 uint64\n\tinflight atomic.Int64 // S3 requests')
rep('func (l *coreLender) init() {','''func (l *coreLender) native5037() func() {
 l.nativeInflight5037.Add(1)
 l.nativeLast5037.Store(time.Now().UnixNano())
 return func(){l.nativeInflight5037.Add(-1)}
}
func (l *coreLender) init() {''')
rep('''		l.busy++
		return nil, false
	}
	l.sample(now)''','''		l.busy++
		return nil, false
	}
	if lendNativeProbe5037 && (l.nativeInflight5037.Load()>0 || now.UnixNano()-l.nativeLast5037.Load()<int64(lendQuiet)) {
		l.nativeBusy5037++
		return nil,false
	}
	l.sample(now)''')
rep('''func (d *nbdLocal) ReadAt(p []byte, off int64) (int, error) {
	d.s.fg.enter()''','''func (d *nbdLocal) ReadAt(p []byte, off int64) (int, error) {
	if lendNativeProbe5037 { defer d.s.lender.native5037()() }
	d.s.fg.enter()''')
rep('''func (d *nbdLocal) edit(n int64, fn func() error) error {
	d.s.fg.enter()''','''func (d *nbdLocal) edit(n int64, fn func() error) error {
	if lendNativeProbe5037 { defer d.s.lender.native5037()() }
	d.s.fg.enter()''')
pathlib.Path(sys.argv[2]).write_text(s)
