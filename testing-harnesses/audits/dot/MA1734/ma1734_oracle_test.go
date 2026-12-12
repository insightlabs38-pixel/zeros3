package main

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"slices"
)

type ma1732OldIndex struct {
	rawLog  uint8
	align   int64
	entries []remoteReadEntry
	bytes   int64
}

func (ri *ma1732OldIndex) find(off uint64) (remoteReadEntry, bool) {
	i, ok := slices.BinarySearchFunc(ri.entries, off, func(e remoteReadEntry, off uint64) int { return cmp.Compare(e.off, off) })
	if !ok {
		return remoteReadEntry{}, false
	}
	return ri.entries[i], true
}

func ma1732OldParse(b []byte) (*ma1732OldIndex, error) {
	bad := func(why string) (*ma1732OldIndex, error) { return nil, fmt.Errorf("read index: %s", why) }
	if len(b) < remoteReadIndexHeader || string(b[:4]) != remoteReadIndexMagic || b[4] != remoteReadIndexVersion {
		return bad("bad header")
	}
	ri := &ma1732OldIndex{rawLog: b[5], bytes: int64(len(b)), align: int64(binary.LittleEndian.Uint32(b[12:16]))}
	if ri.rawLog < packBlockMinLog || ri.rawLog > packBlockMaxLog || b[6] != 0 || b[7] != 0 || ri.align >= 1<<ri.rawLog {
		return bad("bad raw block size")
	}
	count := uint64(binary.LittleEndian.Uint32(b[8:12]))
	if count == 0 || count > uint64(len(b)-remoteReadIndexHeader)/remoteReadIndexEntry {
		return bad("bad entry count")
	}
	at := remoteReadIndexHeader + int(count)*remoteReadIndexEntry
	ri.entries = make([]remoteReadEntry, count)
	for i := range ri.entries {
		e := b[remoteReadIndexHeader+i*remoteReadIndexEntry:]
		off, kind, n := binary.LittleEndian.Uint64(e), e[8], int(binary.LittleEndian.Uint32(e[12:16]))
		if kind > remoteReadRecord || e[9]|e[10]|e[11] != 0 || i > 0 && off <= ri.entries[i-1].off || n > len(b)-at {
			return bad(fmt.Sprintf("bad entry %d", i))
		}
		ri.entries[i] = remoteReadEntry{off: off, kind: kind, data: b[at : at+n : at+n]}
		at += n
	}
	if at != len(b) {
		return bad("entries do not tile the index")
	}
	return ri, nil
}
