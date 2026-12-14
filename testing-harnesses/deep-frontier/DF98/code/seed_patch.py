# seed_patch.py SRC DST: lab-only switch remoteSeedEvicts (false: seeded pages
# and speculative fills take only free disk-cache room, never evicting).
# Used with TestDF98LabSeedAdmission (code/zeros3_df98lab_test.go.txt); not in the engine.
import sys
s = open(sys.argv[1]).read()
def rep(a, b):
    global s
    assert s.count(a) == 1, a[:70]; s = s.replace(a, b)
rep("""	maxPages := max(1, r.pieceBytes()/remotePageBytes)
	name := \"\"""", """	maxPages := max(1, r.pieceBytes()/remotePageBytes)
	evict := remoteSeedEvicts || ctx.Value(remoteBackgroundKey{}) == nil
	name := \"\"""")
rep("""					r.disk.put(name, run[i].k.idx, run[i].data)""", """					r.disk.putAs(name, run[i].k.idx, run[i].data, evict)""")
rep("""			r.disk.put(name, idx, p.data)""", """			r.disk.putAs(name, idx, p.data, remoteSeedEvicts)""")
rep("""func (c *remoteDiskCache) put(name string, idx int64, data []byte) {
	f, fh := c.file(name, true)""", """func (c *remoteDiskCache) put(name string, idx int64, data []byte) { c.putAs(name, idx, data, true) }

var remoteSeedEvicts = true

func (c *remoteDiskCache) putAs(name string, idx int64, data []byte, evict bool) {
	f, fh := c.file(name, true)""")
rep("""	if c.used+c.slot() > c.limit {
		c.evictTo(name, c.limit*9/10)""", """	if c.used+c.slot() > c.limit && evict {
		c.evictTo(name, c.limit*9/10)""")
open(sys.argv[2], "w").write(s)
