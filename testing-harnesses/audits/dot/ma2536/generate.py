from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
a=s.index('func (srv *Server) writeNativeBatchDescribe(')
b=s.index('func decodeNativeBatch[',a)
x=s[a:b]
old='''	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out)
}'''
assert x.count(old)==1
x=x.replace(old,'''	w.Header().Set("Content-Type", "application/json")
	// An ordinary client may advertise gzip automatically. Do not change
	// its behavior unless it also requests this experiment explicitly.
	if len(out) >= 128<<10 && r.Header.Get("X-ZeroS3-Describe-Encoding") == "gzip" &&
		r.Header.Get("Accept-Encoding") == "gzip" {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Add("Vary", "Accept-Encoding, X-ZeroS3-Describe-Encoding")
		w.WriteHeader(http.StatusOK)
		zw := nativeDescribeGzipWriters.Get().(*gzip.Writer)
		zw.Reset(w)
		_, err := zw.Write(out)
		cerr := zw.Close()
		zw.Reset(io.Discard)
		if err == nil && cerr == nil {
			nativeDescribeGzipWriters.Put(zw)
		}
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out)
}

var nativeDescribeGzipWriters = sync.Pool{New: func() any {
	zw, _ := gzip.NewWriterLevel(io.Discard, 3)
	return zw
}}''')
q.write_text(s[:a]+x+s[b:])
