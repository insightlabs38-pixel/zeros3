from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
k='type packCompressor struct {\n'
assert s.count(k)==1
s=s.replace(k,k+'\tlr74Rule func([]byte) bool // lab-only research policy; nil preserves stock\n')
a=s.index('func (c *packCompressor) encodeNative('); b=s.index('// trainPackDict',a)
q=s[a:b]
k='if lzrcWorthTrying(blk) {'
assert q.count(k)==1
q=q.replace(k,'''keep := c.lr74Rule
		if keep == nil {
			keep = lzrcWorthTrying
		}
		if keep(blk) {''')
Path(sys.argv[2]).write_text(s[:a]+q+s[b:])
