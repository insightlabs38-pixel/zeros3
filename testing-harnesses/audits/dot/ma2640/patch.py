from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
old='type syncClientConfig struct {'
assert s.count(old)==1
s=s.replace(old,old+'''
	// Audit-only opt-in. The public CLI continues its current default.
	spoolPlainFallback bool''')
i=s.index('// doPlainPutFallback is')
helper='''// stagePlainPut creates one immutable, seekable request body. A retry
// or redirect reads the captured bytes, not a reopened source path.
func stagePlainPut(path string) (file *os.File, n int64, sum [32]byte, err error) {
	in, err := os.Open(path)
	if err != nil { return nil, 0, sum, err }
	defer in.Close()
	f, err := os.CreateTemp("", "zeros3-sync-plain-*.tmp")
	if err != nil { return nil, 0, sum, err }
	ok := false
	defer func(){
		if !ok { f.Close(); os.Remove(f.Name()) }
	}()
	h := sha256.New()
	n, err = io.CopyBuffer(io.MultiWriter(f,h), struct{io.Reader}{in}, make([]byte,128<<10))
	if err != nil { return nil, 0, sum, err }
	copy(sum[:],h.Sum(nil))
	ok = true
	return f,n,sum,nil
}

'''
s=s[:i]+helper+s[i:]
a=s.index('func doPlainPutFallback(');b=s.index('// syncFile is',a)
m=s[a:b]
old='''	data, err := os.ReadFile(cfg.LocalPath)
	if err != nil {
		return syncStats{}, fmt.Errorf("sync: %w", err)
	}'''
assert m.count(old)==1
m=m.replace(old,'''	var bodyReader io.Reader
	var openBody func()(io.ReadCloser,error)
	var length int64
	var digest [32]byte
	if cfg.spoolPlainFallback {
		f,n,sum,err := stagePlainPut(cfg.LocalPath)
		if err != nil { return syncStats{}, fmt.Errorf("sync: staging fallback PUT: %w", err) }
		defer os.Remove(f.Name())
		defer f.Close()
		length,digest=n,sum
		openBody=func()(io.ReadCloser,error) {
			if n==0 {return http.NoBody,nil}
			return io.NopCloser(io.NewSectionReader(f,0,n)),nil
		}
		bodyReader,_=openBody()
	} else {
		data,err:=os.ReadFile(cfg.LocalPath)
		if err != nil {return syncStats{},fmt.Errorf("sync: %w",err)}
		length,digest=int64(len(data)),sha256.Sum256(data)
		bodyReader=bytes.NewReader(data)
	}''').replace('bytes.NewReader(data))','bodyReader)')
old='	if err := signSigV4Request(req, cfg.Creds, cfg.Region, hex.EncodeToString(sum[:]), time.Now()); err != nil {'
assert m.count(old)==1
m=m.replace('	sum := sha256.Sum256(data)\n','''	if openBody != nil {
		req.ContentLength=length
		req.GetBody=openBody
	}
''').replace(old,old.replace('sum[:]','digest[:]'))
m=m.replace('int64(len(data)), UploadedBytes: int64(len(data))','length, UploadedBytes: length')
Path(sys.argv[2]).write_text(s[:a]+m+s[b:])
