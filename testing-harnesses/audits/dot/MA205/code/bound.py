from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('var rgPlanCacheInflate');b=s.index('// get returns an entry',a)
s=s[:a]+'''// Retained codec state is bounded even if many stores optimize at once.
// A busy pool never delays a cache read or write.
var rgPlanCacheInflate = make(chan io.ReadCloser, 8)
var rgPlanCacheDeflate = make(chan *flate.Writer, 4)

func rgPlanCacheInflateBytes(src []byte) ([]byte,error) {
	var r io.ReadCloser
	select{
	case r=<-rgPlanCacheInflate:
	default: r=flate.NewReader(bytes.NewReader(nil))
	}
	reset:=r.(flate.Resetter)
	err:=reset.Reset(bytes.NewReader(src),nil)
	var out []byte
	if err==nil {out,err=io.ReadAll(io.LimitReader(r,rgPlanCacheEntry+1))}
	r.Close()
	reset.Reset(bytes.NewReader(nil),nil)
	select{case rgPlanCacheInflate<-r:default:}
	return out,err
}

func rgPlanCacheDeflateTo(w io.Writer, v []byte) {
	var zw *flate.Writer
	select{
	case zw=<-rgPlanCacheDeflate:
		zw.Reset(w)
	default: zw,_=flate.NewWriter(w,flate.BestSpeed)
	}
	zw.Write(v)
	zw.Close()
	zw.Reset(io.Discard)
	select{case rgPlanCacheDeflate<-zw:default:}
}

'''+s[b:]
old='''	zw := rgPlanCacheDeflate.Get().(*flate.Writer)
	zw.Reset(&z)
	zw.Write(raw)
	zw.Close()
	zw.Reset(io.Discard)
	rgPlanCacheDeflate.Put(zw)'''
assert old in s
s=s.replace(old,'\trgPlanCacheDeflateTo(&z, raw)',1);p.write_text(s)
