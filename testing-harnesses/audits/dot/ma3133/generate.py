from pathlib import Path
import sys
code=Path(sys.argv[1]).read_text()
a=code.index('func (s *Store) repairScrubReport(')
b=code.index('\nfunc (p packInventoryFile) scrubID',a)
part=code[a:b]
old='cache := map[[32]byte][]byte{}'
assert part.count(old)==1
part=part.replace(old,'''cache := ma3133RepairCache{data: make(map[[32]byte][]byte), limit: 16 << 20}
    cache.once = make(map[string]bool)
    for _, records := range requested {
        for _, issue := range records {
            _, seen := cache.once[issue.SHA256]
            cache.once[issue.SHA256] = !seen
        }
    }''',1)
old='p, requested[id], peer, cache, &result'
assert part.count(old)==1
part=part.replace(old,'p, requested[id], peer, &cache, &result',1)
old='cache map[[32]byte][]byte, result'
assert part.count(old)==1
part=part.replace(old,'cache *ma3133RepairCache, result',1)
old='data = cache[e.sha]'
assert part.count(old)==1
part=part.replace(old,'data = cache.data[e.sha]',1)
old='cache[e.sha] = data'
assert part.count(old)==1
part=part.replace(old,'cache.keep(digest, e.sha, data)',1)
prototype='''
// ma3133RepairCache belongs to one repair command; hints only admit bytes
// that passed the normal validation.
type ma3133RepairCache struct {
    data map[[32]byte][]byte
    once map[string]bool
    used,limit int
}

func (c *ma3133RepairCache) keep(digest string, key [32]byte, body []byte) {
    once,seen := c.once[digest]
    if !seen || once || c.data[key]!=nil || cap(body)>c.limit-c.used { return }
    c.data[key]=body
    c.used+=cap(body)
}
'''
Path(sys.argv[2]).write_text(code[:a]+prototype+'\n'+part+code[b:])
