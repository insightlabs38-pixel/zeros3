from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
rep('type repGTzreader struct {','''var ma826Mode int
var ma826Pools [3]sync.Pool
type repGTzreader struct {
	reuseInflate io.ReadCloser
	copyScratch []byte''')
rep('func repGTgetZReader() *repGTzreader { return repGTzpool.Get().(*repGTzreader) }','''func repGTgetZReader() *repGTzreader {
 if ma826Mode==0{return repGTzpool.Get().(*repGTzreader)}
 if z,ok:=ma826Pools[ma826Mode-1].Get().(*repGTzreader);ok{return z}
 return new(repGTzreader)
}''')
rep('func repGTputZReader(z *repGTzreader) { z.r = nil; repGTzpool.Put(z) }','''func repGTputZReader(z *repGTzreader) {
 z.r = nil
 if ma826Mode==0{repGTzpool.Put(z)}else{ma826Pools[ma826Mode-1].Put(z)}
}''')
old='''	fr := flate.NewReader(z)
	defer fr.Close()
	sink := &repGTadlerSink{h: adler32.New()}
	n, err := io.Copy(io.MultiWriter(sink, w), io.LimitReader(fr, want+1))'''
new='''	var fr io.ReadCloser
	if ma826Mode&1!=0{
		fr=z.reuseInflate
		if fr==nil{
			fr=flate.NewReader(z)
			z.reuseInflate=fr
		}else if err:=fr.(flate.Resetter).Reset(z,nil);err!=nil{
			return 0,repGTcorrupt("inflate reset: %v",err)
		}
	}else{fr=flate.NewReader(z)}
	defer fr.Close()
	sink := &repGTadlerSink{h: adler32.New()}
	dst,src:=io.MultiWriter(sink,w),io.LimitReader(fr,want+1)
	var n int64
	var err error
	if ma826Mode&2!=0{
		if z.copyScratch==nil{z.copyScratch=make([]byte,32<<10)}
		// Match io.Copy's short LimitedReader buffer size.
		n,err=io.CopyBuffer(dst,src,z.copyScratch[:max(1,min(int64(len(z.copyScratch)),want+1))])
	}else{n,err=io.Copy(dst,src)}'''
rep(old,new)
p.unlink();p.write_text(s)
