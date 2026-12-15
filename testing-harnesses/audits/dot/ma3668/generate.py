from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def one(old,new):
 global s
 assert s.count(old)==1,(old,s.count(old))
 s=s.replace(old,new,1)
one('type repIRStreamDecodeOptions struct {','''var ma3668Mode int
type ma3668EntryScratch struct {ring,feed []byte}
type repIRStreamDecodeOptions struct {
	entryScratch *ma3668EntryScratch''')
one('''	win := repDFNewWindow(int(min(int64(opt.MaxUnitPlain+2*repIRwarmMax+4096+repIRdecodeAhead), total+4096)))''','''	capacity:=int(min(int64(opt.MaxUnitPlain+2*repIRwarmMax+4096+repIRdecodeAhead),total+4096))
	var win *repDFWindow
	if opt.entryScratch!=nil && ma3668Mode&1!=0 && capacity<=128<<10 {
		sz:=1<<15
		for sz<capacity {sz<<=1}
		ring:=opt.entryScratch.ring
		if cap(ring)<sz {ring=make([]byte,sz)}
		ring=ring[:sz]
		opt.entryScratch.ring=ring
		// Read checks requested offsets against n, initially zero.
		// All newly accessible offsets are filled by plainFeed.
		win=&repDFWindow{buf:ring,mask:int64(sz-1)}
	} else {
		win=repDFNewWindow(capacity)
	}''')
one('''	rd := &repIRplainFeed{r: plain, win: win}''','''	rd := &repIRplainFeed{r: plain, win: win}
	if opt.entryScratch!=nil && ma3668Mode&2!=0 && total>0 {
		if opt.entryScratch.feed==nil {opt.entryScratch.feed=make([]byte,32<<10)}
		rd.buf=opt.entryScratch.feed
	}''')
one('''func zipWrite(c *repCall, k int, s *zipSeg, plain io.ReaderAt, lo, hi int64, w io.Writer) error {''','''func zipWrite(c *repCall,k int,s *zipSeg,plain io.ReaderAt,lo,hi int64,w io.Writer)error{
	return ma3668ZipWrite(c,k,s,plain,lo,hi,w,nil)
}
func ma3668ZipWrite(c *repCall, k int, s *zipSeg, plain io.ReaderAt, lo, hi int64, w io.Writer, pool chan *ma3668EntryScratch) error {''')
one('''	opt := repIRStreamDecodeOptions{Workers: 1}
	if s.index != nil {''','''	opt := repIRStreamDecodeOptions{Workers:1}
	if pool!=nil {
		select{case opt.entryScratch=<-pool:default:opt.entryScratch=&ma3668EntryScratch{}}
		defer func(){pool<-opt.entryScratch}()
	}
	if s.index != nil {''')
one('''	clip := func(c *repCall, k int, w io.Writer) error {
		s := &segs[k]
		return zipWrite(c, k, s, plain, max(off, s.out)-s.out, min(end, s.out+s.outLen)-s.out, w)
	}
	workers := min(runtime.GOMAXPROCS(0), 4)''','''	workers:=min(runtime.GOMAXPROCS(0),4)
	var pool chan *ma3668EntryScratch
	if ma3668Mode!=0 && j-i>=8 {pool=make(chan *ma3668EntryScratch,workers)}
	clip:=func(c *repCall,k int,w io.Writer)error{
		s:=&segs[k]
		return ma3668ZipWrite(c,k,s,plain,max(off,s.out)-s.out,min(end,s.out+s.outLen)-s.out,w,pool)
	}''')
b.write_text(s)
