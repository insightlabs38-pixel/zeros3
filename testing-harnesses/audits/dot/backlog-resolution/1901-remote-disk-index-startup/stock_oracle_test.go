package main

import (
	"encoding/binary"
	"hash/crc32"
	"math/bits"
)

func (c *remoteDiskCache) stockLoad1901() bool {
	fi, err := c.index.Stat()
	if err != nil || fi.Size() < remoteDiskRecord || fi.Size() > (remoteDiskSlotMax+1)*remoteDiskRecord {
		return false
	}
	b := make([]byte, fi.Size()/remoteDiskRecord*remoteDiskRecord)
	if n, err := c.index.ReadAt(b, 0); n < len(b) && err != nil {
		return false
	}
	h := b[:remoteDiskRecord]
	if string(h[:4]) != remoteDiskMagic || int64(binary.LittleEndian.Uint32(h[4:])) != remotePageBytes ||
		binary.LittleEndian.Uint32(h[8:]) != remoteDiskExtent || crc32.Checksum(h[:60], packCRC) != binary.LittleEndian.Uint32(h[60:]) {
		return false
	}
	c.clock = binary.LittleEndian.Uint32(h[12:])
	c.ext = make([]remoteDiskExt, len(b)/remoteDiskRecord-1)
	for i := range c.ext {
		e, ok := parseRemoteDiskExt(b[(i+1)*remoteDiskRecord:][:remoteDiskRecord])
		if _, dup := c.at[e.remoteDiskKey]; !ok || dup {
			c.free = append(c.free, uint32(i))
			continue
		}
		c.ext[i], c.at[e.remoteDiskKey] = e, uint32(i)
		c.pages += int64(bits.OnesCount8(e.mask))
		if int32(e.since-c.clock) > 0 { // the header is written now and then
			c.clock = e.since
		}
	}
	return true
}
