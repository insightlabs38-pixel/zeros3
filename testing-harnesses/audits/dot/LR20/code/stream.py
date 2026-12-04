from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();mode=sys.argv[3]
assert mode in {'sized','reuse','reuse2'}
def part(start,end,old,new):
 global s
 i=s.index(start);j=s.index(end,i+len(start))
 q=s[i:j]
 assert q.count(old)==1,(q.count(old),old[:150])
 s=s[:i]+q.replace(old,new)+s[j:]
part('type repStreamReader','// repChanWriter','''	src    *storeRepSource
''','''	src *storeRepSource
	expected int64 // zero means unknown; controls capacity, never proof or emission
''')
part('type repChanWriter','const repStreamPiece','''	buf []byte
''','''	buf []byte
	sent int64
''')
part('func (w *repChanWriter) Write','func (w *repChanWriter) flush','''		if w.buf == nil {
			w.buf = make([]byte, 0, repStreamPiece)
		}''','''		if w.buf == nil {
			capacity:=repStreamPiece
			if left:=w.r.expected-w.sent;left>0&&left<repStreamPiece&&int64(len(p))<=left{capacity=int(left)}
			w.buf=make([]byte,0,capacity)
		} else if cap(w.buf)<repStreamPiece && len(p)>cap(w.buf)-len(w.buf) {
			// Even when a caller's size hint proves too small, preserve
			// the original full-piece flush boundary and proof timing.
			old:=w.buf
			w.buf=make([]byte,len(old),repStreamPiece)
			copy(w.buf,old)
		}''')
part('func (w *repChanWriter) Write','func (w *repChanWriter) flush','if len(w.buf) == cap(w.buf) {','if len(w.buf) == repStreamPiece {')
part('func (w *repChanWriter) flush','// startRepStream runs','''	case w.r.ch <- piece:
		return nil''','''	case w.r.ch <- piece:
		w.sent+=int64(len(piece))
		return nil''')
part('func startRepStream','func (r *repStreamReader) next','''	r := &repStreamReader{ch: make(chan []byte, 4), done: make(chan struct{}), src: src}''','''	return startRepStreamSized(src,produce,0)
}

func startRepStreamSized(src *storeRepSource, produce func(w io.Writer) error, expected int64) *repStreamReader {
	r:=&repStreamReader{ch:make(chan []byte,4),done:make(chan struct{}),src:src,expected:expected}''')
part('func (s *Store) repOpenEnvReader','// openObjectReader is','rd := startRepStream(src, produce)','rd := startRepStreamSized(src, produce, rng.end-rng.start+1)')
if mode in {'reuse','reuse2'}:
 part('type repStreamReader','// repChanWriter','''	expected int64 // zero means unknown; controls capacity, never proof or emission
''','''	expected int64 // zero means unknown; controls capacity, never proof or emission
	freeHTTP chan []byte // opt-in release by the synchronous HTTP consumer only
''')
 part('func startRepStreamSized','func (r *repStreamReader) next','''	go func() {''','''	if expected>2*repStreamPiece {r.freeHTTP=make(chan []byte,'''+('1' if mode=='reuse' else '2')+''')}
	go func() {''')
 part('func (w *repChanWriter) Write','func (w *repChanWriter) flush','''			w.buf=make([]byte,0,capacity)''','''			if capacity==repStreamPiece&&w.r.freeHTTP!=nil{
				select{case b:=<-w.r.freeHTTP:w.buf=b[:0];default:}
			}
			if w.buf==nil{w.buf=make([]byte,0,capacity)}''')
 part('func (r *repStreamReader) close','// primedReader hands','''	r.src.close()
}''','''	r.src.close()
}

// releaseHTTPPiece returns a full representation slab only after the
// synchronous response writer has returned. Ordinary objectReader callers
// retain their existing ownership; first-piece fallback is unchanged.
func (r *repStreamReader) releaseHTTPPiece(b []byte) {
	if r.freeHTTP==nil||len(b)!=repStreamPiece||cap(b)!=repStreamPiece{return}
	select{case r.freeHTTP<-b[:0]:default:}
}''')
 start='func (srv *Server) handleGetObject'
 end='func (srv *Server) handleHeadObject'
 part(start,end,'''	for ; err == nil; data, err = rd.next() {''','''	var repHTTP *repStreamReader
	if p,ok:=rd.(*primedReader);ok{repHTTP,_=p.rd.(*repStreamReader)}
	for ; err == nil; data, err = rd.next() {''')
 part(start,end,'''		if _, werr := w.Write(data); werr != nil {
			return
		}
	}''','''		if _, werr := w.Write(data); werr != nil {
			return
		}
		if repHTTP!=nil {repHTTP.releaseHTTPPiece(data)}
	}''')
Path(sys.argv[2]).write_text(s)
