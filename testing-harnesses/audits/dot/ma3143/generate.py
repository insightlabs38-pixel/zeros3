from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) repairScrubReport(')
b=s.index('\nfunc (p packInventoryFile) scrubID',a)
f=s[a:b]
old='cache := map[[32]byte][]byte{}'
assert f.count(old)==1
f=f.replace(old,'''cache := ma3143DonorCache{remaining:make(map[string]int),data:make(map[[32]byte][]byte)}
    for _, records:=range requested {
        for _, issue:=range records {cache.remaining[issue.SHA256]++}
    }''',1)
for before,after in [
  ('p, requested[id], peer, cache, &result','p, requested[id], peer, &cache, &result'),
  ('cache map[[32]byte][]byte, result','cache *ma3143DonorCache, result'),
  ('payloadOK := decodeErr == nil','payloadOK := decodeErr == nil\n        cached, keep:=cache.take(digest,e.sha)'),
  ('data = cache[e.sha]','data = cached'),
  ('cache[e.sha] = data','if keep { cache.data[e.sha] = data }'),
]:
    assert f.count(before)==1,before
    f=f.replace(before,after,1)
helper='''
type ma3143DonorCache struct {
    remaining map[string]int
    data map[[32]byte][]byte
}

func (c *ma3143DonorCache) take(digest string,key [32]byte)([]byte,bool){
    current:=c.data[key]
    n:=c.remaining[digest]
    if n<=1 {
        delete(c.remaining,digest)
        delete(c.data,key)
        return current,false
    }
    c.remaining[digest]=n-1
    return current,true
}
'''
Path(sys.argv[2]).write_text(s[:a]+helper+'\n'+f+s[b:])
