from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
a=s.index("func xdFramePayload(");b=s.index("// xdLZRCRecode ",a)
r=s[a:b]
needle='''		for _, k := range try {
			z := xdDeflateDict(progs[k].prog, dict)
'''
new='''		var writer *flate.Writer
		for _, k := range try {
			var z []byte
			if ma3052Reuse && len(try)>1 {
				z=ma3052ResetDict(&writer,progs[k].prog,dict)
			} else {
				z=xdDeflateDict(progs[k].prog, dict)
			}
'''
assert r.count(needle)==1
h='''var ma3052Reuse bool
var ma3052Resets atomic.Int64

// Reset reinstalls this writer's original dictionary. The caller passes
// one writer per dictionary, and each call owns its output buffer.
func ma3052ResetDict(w **flate.Writer, b, dict []byte) []byte {
	var out bytes.Buffer
	if *w==nil {
		*w,_=flate.NewWriterDict(&out,6,dict)
	} else {
		(*w).Reset(&out)
		ma3052Resets.Add(1)
	}
	_,_=(*w).Write(b)
	_=(*w).Close()
	return out.Bytes()
}

'''
dst.write_text(s[:a]+h+r.replace(needle,new,1)+s[b:])
