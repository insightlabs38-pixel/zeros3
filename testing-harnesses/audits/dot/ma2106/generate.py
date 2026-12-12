from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();a=s.index("type xdProgCache struct {");b=s.index("// xdProgCacheStats",a)
q=s[a:b]
def sub(old,new,count=1):
 global q
 assert q.count(old)==count,(old,q.count(old))
 q=q.replace(old,new)
sub("gq         []xdProgKey","gq         []*[xdProgGhostBlock]xdProgKey")
sub("nq   [][32]byte","nq   []*[xdProgScanBlock][32]byte")
sub("const xdProgGhostKeys = 4096","""const (
    xdProgGhostKeys = 4096
    xdProgGhostBlock = 64
    xdProgScanKeys = 1024
    xdProgScanBlock = 32
)""")
sub("const xdProgScanKeys = 1024\n\n","")
sub("ghost: map[xdProgKey]struct{}{}, gq: make([]xdProgKey, xdProgGhostKeys),\n\t\tnext: map[[32]byte]int64{}, nq: make([][32]byte, xdProgScanKeys)", "ghost: map[xdProgKey]struct{}{}, next: map[[32]byte]int64{}")
sub('''if old := c.nq[c.ni]; old != ([32]byte{}) {
            delete(c.next, old)
        }
        c.nq[c.ni], c.ni = sha, (c.ni+1)%len(c.nq)'''.replace('            ', '\t\t\t').replace('        ', '\t\t'),'''if c.nq == nil {
            c.nq = make([]*[xdProgScanBlock][32]byte, xdProgScanKeys / xdProgScanBlock)
        }
        i := c.ni / xdProgScanBlock
        blk := c.nq[i]
        if blk == nil {
            blk = new([xdProgScanBlock][32]byte)
            c.nq[i] = blk
        }
        j := c.ni % xdProgScanBlock
        if old := blk[j]; old != ([32]byte{}) {
            delete(c.next, old)
        }
        blk[j], c.ni = sha, (c.ni+1)%xdProgScanKeys''')
sub('''c.ghost, c.gi = map[xdProgKey]struct{}{}, 0
	clear(c.gq)
	c.next, c.ni = map[[32]byte]int64{}, 0
	clear(c.nq)''','c.clearHistory()',2)
sub("if old := c.gq[c.gi]; old != (xdProgKey{}) {","""if c.gq == nil {
        c.gq = make([]*[xdProgGhostBlock]xdProgKey, xdProgGhostKeys / xdProgGhostBlock)
    }
    i := c.gi / xdProgGhostBlock
    blk := c.gq[i]
    if blk == nil {
        blk = new([xdProgGhostBlock]xdProgKey)
        c.gq[i] = blk
    }
    j := c.gi % xdProgGhostBlock
    if old := blk[j]; old != (xdProgKey{}) {""")
sub("c.gq[c.gi], c.gi = k, (c.gi+1)%len(c.gq)", "blk[j], c.gi = k, (c.gi+1)%xdProgGhostKeys")
sub("func (c *xdProgCache) generation()",'''func (c *xdProgCache) generation()''')
marker="// generation is the current purge generation"
sub(marker,'''// clearHistory resets both rings without allocating unused blocks. Called with mu held.
func (c *xdProgCache) clearHistory() {
    c.ghost, c.gi = map[xdProgKey]struct{}{}, 0
    for _, blk := range c.gq {
        if blk != nil { clear(blk[:]) }
    }
    c.next, c.ni = map[[32]byte]int64{}, 0
    for _, blk := range c.nq {
        if blk != nil { clear(blk[:]) }
    }
}

'''+marker)
p.write_text(s[:a]+q+s[b:])
