from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func (k *repDXwalker) stringData(');z=s.index('\n// Port source',a)
f=s[a:z]
needle='''			b := c.b.span(c.p, 1)[0]
			c.p++
			if b == 0 {
				break
			}'''
assert f.count(needle)==1
fast='''			// Stay inside already resident source bytes and inspect no further
			// than the original inclusive string-length cap. The slow step
			// still owns every refill and its original error order.
			src := c.b
			at := c.p-src.lo
			if c.p<src.size && at>=0 && at<int64(len(src.buf)) {
				n:=min(c.end-c.p,src.size-c.p,int64(len(src.buf))-at)
				room:=int64(k.f.Lim.MaxStrLen)-(c.p-start)
				if room<n-1 {n=room+1}
				if i:=bytes.IndexByte(src.buf[at:at+n],0);i>=0 {
					c.p+=int64(i)+1
					break
				}
				c.p+=n
				continue
			}
'''
f=f.replace(needle,fast+needle)
Path(dst).write_text(s[:a]+f+s[z:])
