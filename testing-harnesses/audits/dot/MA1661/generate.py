from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func txnRedo(');b=s.index('// txnSharedWaits',a)
q=s[a:b]
q=q.replace('var compare []byte','''var compare, window []byte
	var winOff int64
	var winEnd int64
	readCompare := func(buf []byte, offset int64) error {
		ma1661Ops++
		ma1661Bytes+=uint64(len(buf))
		_,err:=f.ReadAt(buf,offset)
		return err
	}''')
x=q.index('\t\t\tcompare = slices.Grow(');y=q.index('\n\t\t\tif bytes.Equal',x)
q=q[:x]+'''			if ma1661Window > 0 && (u.off < winOff || u.end() > winEnd) {
				en := u.end()
				for j := i+1; j<len(units); j++ {
					v:=&units[j]
					if v.off != en || v.end() > size || v.end()-u.off > int64(ma1661Window) {
						break
					}
					en=v.end()
				}
				if en > u.end() {
					window=slices.Grow(window[:0],int(en-u.off))[:int(en-u.off)]
					if err:=readCompare(window,u.off); err==nil {
						winOff,winEnd=u.off,en
					} else {
						// Fall back to exact unit reads to retain normal error ordering.
						winEnd=0
					}
				}
			}
			var got []byte
			if ma1661Window > 0 && u.off >= winOff && u.end() <= winEnd {
				got=window[u.off-winOff:u.end()-winOff]
			} else {
				compare = slices.Grow(compare[:0],len(u.frames))[:len(u.frames)]
				got=compare
				if err:=readCompare(got,u.off); err!=nil {return 0,err}
			}'''+q[y:]
s=s[:a]+'''var ma1661Window int
var ma1661Ops,ma1661Bytes uint64

'''+q+s[b:]
p.write_text(s)
