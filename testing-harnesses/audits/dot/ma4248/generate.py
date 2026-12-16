from pathlib import Path
import sys
src,out,control=map(Path,sys.argv[1:])
s=src.read_text()
i=s.index("func (c *chunkCache) offerAs(")
j=s.index("\n// adapt closes",i)
p=s[i:j]
old="\tcp := bytes.Clone(data)"
assert p.count(old)==1 and p.count("int64(len(cp))+128")==1
q=p.replace(old,'''    cost := int64(len(data)) + 128
    // A shard can never hold an oversized chunk. Keep the door and
    // retirement/adaptation behavior, but do not make a discarded copy.
    if cost > sh.cap {
        sh.mu.Lock()
        if epoch != c.epoch.Load() {
            sh.mu.Unlock()
            sh.stale.Add(1)
            return
        }
        sh.mu.Unlock()
        return
    }
    cp := bytes.Clone(data)''').replace("int64(len(cp))+128","cost")
out.write_text(s[:i]+q+s[j:])
control.write_text('package main\nimport ("bytes"; "encoding/binary")\n'+p.replace(" offerAs("," ma4248Incumbent(",1))
