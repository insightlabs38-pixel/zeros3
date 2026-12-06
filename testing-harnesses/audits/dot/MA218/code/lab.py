from pathlib import Path
import sys
z=Path(sys.argv[1]).read_text()
i=z.index('const remoteDiskMagic')
a,s=z[:i],z[i:]
def once(x,y):
    global s
    assert s.count(x)==1,(x,s.count(x))
    s=s.replace(x,y,1)
once('const remoteDiskMagic = "ZRCP"','''const remoteDiskMagic = "ZRCP"

// Lab only: use small scoped files as a reclaim unit for large sparse objects.
var ma218Pages = func() int64 {
	v,_ := strconv.ParseInt(os.Getenv("ZEROS3_MA218_PAGES"),10,64)
	if v==64 || v==256 || v==512 { return v }
	return 0
}()
func ma218DiskSlot(name string, idx int64) (string,int64) {
	if ma218Pages == 0 { return name,idx }
	// Preserve original identity prefix and bind to layout width and group id.
	// Existing .rpc files remain counted and evictable but are not admitted as hits.
	base := strings.TrimSuffix(name, ".rpc")
	var key [96]byte
	b := append(key[:0],base...)
	b = strconv.AppendInt(append(b,'.','s'),ma218Pages,10)
	b = strconv.AppendInt(append(b,'.'),idx/ma218Pages,10)
	return string(append(b,".rpc"...)),idx%ma218Pages
}''')
once('''	f, fh := c.file(name, false)
	if f == nil {
		c.stats.DiskMisses.Add(1)''','''	diskName, slot := ma218DiskSlot(name,idx)
	f, fh := c.file(diskName, false)
	if f == nil {
		c.stats.DiskMisses.Add(1)''')
once('fh.ReadAt(buf, idx*c.slot())','fh.ReadAt(buf, slot*c.slot())')
once('''func (c *remoteDiskCache) put(name string, idx int64, data []byte) {
	f, fh := c.file(name, true)''','''func (c *remoteDiskCache) put(name string, idx int64, data []byte) {
	name, slot := ma218DiskSlot(name,idx)
	f, fh := c.file(name, true)''')
once('c.writeCharge(idx*c.slot(), int64(len(data)+8))','c.writeCharge(slot*c.slot(), int64(len(data)+8))')
once('fh.WriteAt(buf, idx*c.slot())','fh.WriteAt(buf, slot*c.slot())')
once('''	if f, fh := c.file(name, false); f != nil {
		var word [8]byte
		off := idx*c.slot() + width''','''	diskName, slot := ma218DiskSlot(name,idx)
	if f, fh := c.file(diskName, false); f != nil {
		var word [8]byte
		off := slot*c.slot() + width''')
Path(sys.argv[2]).write_text(a+s)
