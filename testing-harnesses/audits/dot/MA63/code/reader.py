from pathlib import Path
import sys
source=Path(sys.argv[1]).read_text()
a="""// get returns an entry's payload, or nil. A file that does not carry its own key and a valid CRC is"""
b="""// Keep a bounded number of idle readers; never pin a compressed entry in
// the pool. Reset uses the same raw flate format as a freshly opened reader.
var rgPlanCacheReaders = make(chan io.ReadCloser, 2)

func rgPlanCacheInflate(payload []byte) ([]byte, error) {
	src := bytes.NewReader(payload)
	var r io.ReadCloser
	select {
	case r = <-rgPlanCacheReaders:
		if err := r.(flate.Resetter).Reset(src, nil); err != nil {
			r.Close()
			return nil, err
		}
	default:
		r = flate.NewReader(src)
	}
	b, err := io.ReadAll(io.LimitReader(r, rgPlanCacheEntry+1))
	r.Close()
	if r.(flate.Resetter).Reset(bytes.NewReader(nil), nil) == nil {
		select {
		case rgPlanCacheReaders <- r:
		default:
		}
	}
	return b, err
}

// get returns an entry's payload, or nil. A file that does not carry its own key and a valid CRC is"""
assert source.count(a)==1
source=source.replace(a,b)
a="io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(payload)), rgPlanCacheEntry+1))"
assert source.count(a)==1
source=source.replace(a,"rgPlanCacheInflate(payload)")
Path(sys.argv[2]).write_text(source)
