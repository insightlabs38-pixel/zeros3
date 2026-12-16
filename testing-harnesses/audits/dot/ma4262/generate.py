from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
old="func (c *chunkCache) repeat(sum *[32]byte) bool {"
assert s.count(old)==1
s=s.replace(old,'''func (c *chunkCache) repeatForWhole(sum *[32]byte,length int64) bool {
    if ma4262Mode.Load()!=0 && (!c.enabled() || length<0 || length>c.shard(sum).cap-128) {
        return false
    }
    return c.repeat(sum)
}

'''+old,1)
for x,y in (("m.cc.repeat(&sum)","m.cc.repeatForWhole(&sum,length)"),
            ("c.cc.repeat(&p.SHA)","c.cc.repeatForWhole(&p.SHA,p.Len)")):
    assert s.count(x)==1
    s=s.replace(x,y,1)
b.write_text(s)
