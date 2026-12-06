from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
i=src.index('const remoteDiskMagic')
pre,s=src[:i],src[i:]
def once(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b,1)
once('const remoteDiskMagic = "ZRCP"', '''const remoteDiskMagic = "ZRCP"
// Lab only: default remains byte-identical inline. Select before workers start.
var ma217Layout = os.Getenv("ZEROS3_MA217_LAYOUT")

func ma217Grouped() bool { return ma217Layout == "grouped" && remotePageBytes%4096 == 0 }

// Each 512-page run starts with one A=4 KiB tag sector, then aligned pages.
func (c *remoteDiskCache) ma217Offsets(idx, size int64) (int64, int64) {
	if ma217Grouped() {
		const tags,group = int64(4096),int64(512)
		base := idx/group*(tags+group*remotePageBytes)
		j := idx%group
		return base+tags+j*remotePageBytes,base+j*8
	}
	off := idx*c.slot()
	return off,off+size
}''')
once('''	b = strconv.AppendInt(append(b, 0), remotePageBytes, 10)
	h := sha256.Sum256(b)''','''	b = strconv.AppendInt(append(b, 0), remotePageBytes, 10)
	if ma217Grouped() { b = append(b, 0, 'g', '5', '1', '2') }
	h := sha256.Sum256(b)''')
old='''	var buf []byte
	full := int64(n) == remotePageBytes
	if full {
		if *scratch == nil {
			*scratch = make([]byte, n+8)
		}
		buf = *scratch
	} else {
		buf = make([]byte, n+8)
	}
	if _, err := fh.ReadAt(buf, idx*c.slot()); err != nil {
		c.stats.DiskMisses.Add(1)
		return nil, false
	}
	t := buf[n:]
'''
new='''	var head [8]byte
	separate := ma217Layout == "tag-first" || ma217Grouped()
	if separate {
		_, off := c.ma217Offsets(idx, int64(n))
		if _, err := fh.ReadAt(head[:], off); err != nil || string(head[:4]) != remoteDiskMagic {
			c.stats.DiskMisses.Add(1)
			return nil, false
		}
	}
	var buf []byte
	full := int64(n) == remotePageBytes
	if full {
		if *scratch == nil {
			*scratch = make([]byte, n+8)
		}
		buf = *scratch
	} else {
		buf = make([]byte, n+8)
	}
	t := buf[n:]
	body := buf
	off := idx*c.slot()
	if separate {
		off, _ = c.ma217Offsets(idx, int64(n))
		body = buf[:n]
		t = head[:]
	}
	if _, err := fh.ReadAt(body, off); err != nil {
		c.stats.DiskMisses.Add(1)
		return nil, false
	}
'''
once(old,new)
once('''	reserve := c.writeCharge(idx*c.slot(), int64(len(data)+8))
	if !cacheSpare''','''	reserve := c.writeCharge(idx*c.slot(), int64(len(data)+8))
	if ma217Grouped() {
		off, tag := c.ma217Offsets(idx, int64(len(data)))
		reserve = c.writeCharge(off,int64(len(data))) + c.writeCharge(tag,8)
	}
	if !cacheSpare''')
once('''	defer c.receipt(name, f, fh, reserve)
	var buf []byte''','''	defer c.receipt(name, f, fh, reserve)
	if ma217Grouped() {
		off, tag := c.ma217Offsets(idx, int64(len(data)))
		var word [8]byte
		copy(word[:4],remoteDiskMagic)
		binary.LittleEndian.PutUint32(word[4:], remoteDiskCRC(idx,data))
		if _,e := fh.WriteAt(data, off); e != nil { return }
		if _,e := fh.WriteAt(word[:], tag); e != nil { return }
		c.stats.DiskWrites.Add(1)
		return
	}
	var buf []byte''')
once('off := idx*c.slot() + width','_, off := c.ma217Offsets(idx, width)')
Path(sys.argv[2]).write_text(pre+s)
