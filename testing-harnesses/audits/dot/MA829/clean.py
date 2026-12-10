from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
needle='type repGTzreader struct {'
assert s.count(needle)==1
s=s.replace(needle,'''type repGTflateReader interface {
	io.ReadCloser
	flate.Resetter
}

type repGTzreader struct {
	inflater repGTflateReader // references this byte reader, not the underlying ReaderAt''')
needle='''	fr := flate.NewReader(z)
	defer fr.Close()
	sink := &repGTadlerSink{h: adler32.New()}'''
new='''	fr:=z.inflater
	if fr==nil{
		fr=flate.NewReader(z).(repGTflateReader)
		z.inflater=fr
	}else if err:=fr.Reset(z,nil);err!=nil{
		return 0,repGTcorrupt("inflate reset: %v",err)
	}
	defer fr.Close()
	sink := &repGTadlerSink{h: adler32.New()}'''
assert s.count(needle)==1
p.unlink();p.write_text(s.replace(needle,new))
