from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
o='''	if admit {
		g.cache.put(ck, buf)
	}'''
assert s.count(o)==1
s=s.replace(o,'''	if admit || lr542ScanPages == -1 && g.cache.scanAgain(ck) {
		g.cache.put(ck, buf)
	}''')
o='lr542ScanPages <= 0 || it.pg-it.firstPage < lr542ScanPages'
assert s.count(o)==1
s=s.replace(o,'lr542ScanPages == 0 || (lr542ScanPages > 0 && it.pg-it.firstPage < lr542ScanPages)')
o='type nsPageShard struct {'
assert s.count(o)==1
s=s.replace(o,'''type nsPageShard struct {
	scanGhost [8]nsPageKey
	nextGhost uint8''')
o='func (c *nsPageCache) put(k nsPageKey, data []byte) {'
assert s.count(o)==1
s=s.replace(o,'''// scanAgain remembers a bounded set of non-resident scan misses. It is
// consulted only by scan misses, never by normal hits or demand lookups.
func (c *nsPageCache) scanAgain(k nsPageKey) bool {
	sh:=c.shard(k)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	for i,v:=range sh.scanGhost {
		if v==k {
			sh.scanGhost[i]=nsPageKey{}
			return true
		}
	}
	i:=int(sh.nextGhost)%len(sh.scanGhost)
	sh.scanGhost[i]=k
	sh.nextGhost++
	return false
}

'''+o)
p.write_text(s)
