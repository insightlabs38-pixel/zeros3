from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func openLocRun(');b=s.index('// spanN is span',a)
x=s[a:b]
i=x.index('\tr.tbl = make([]uint32, nbk+1)')
j=x.index('\traw = make([]byte, int(np)*locRunPackEntry)',i)
x=x[:i]+'''	tableBytes:=raw[r.count*2:]
	direct:=ma2882Direct.Load()&&r.count>=65536&&r.ma2882FromBytes(tableBytes,nbk)
	if !direct{
		r.tbl=make([]uint32,nbk+1)
		for i:=1;i<=nbk;i++{r.tbl[i]=binary.LittleEndian.Uint32(tableBytes[(i-1)*4:])}
	}
	for b:=uint32(0);b<uint32(nbk);b++{
		lo,end:=r.ma2879Bounds(b)
		if end<lo||end>uint32(r.count)||!slices.IsSorted(r.fps[lo:end]){
			return fail(errors.New("bucket table is not monotone"))
		}
	}
	_,end:=r.ma2879Bounds(uint32(nbk-1))
	if end!=uint32(r.count){return fail(errors.New("bucket table does not cover the rows"))}
'''+x[j:]
x=x.replace('if ma2879Compact.Load()&&r.count>=65536','if !direct&&ma2879Compact.Load()&&r.count>=65536')
assert '!direct&&ma2879Compact' in x
metadata='''var ma2882Direct atomic.Bool

func (r *locRun) ma2882FromBytes(raw []byte,n int)bool{
	at:=func(i int)uint32{
		if i==0{return 0}
		return binary.LittleEndian.Uint32(raw[(i-1)*4:])
	}
	var start uint32
	for i:=0;i<=n;i++{
		x:=at(i)
		if i&31==0{start=x}
		if x-start>255{return false}
	}
	base:=make([]uint32,(n+32)/32)
	byteDelta:=make([]uint8,n+1)
	for i:=range base{base[i]=at(i*32)}
	for i:=range byteDelta{byteDelta[i]=uint8(at(i)-base[i>>5])}
	r.bucketBase,r.bucketByte=base,byteDelta
	return true
}

'''
Path(sys.argv[2]).write_text(s[:a]+metadata+x+s[b:])
