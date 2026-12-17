from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
def one(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new,1)
one('entries []remoteReadEntry\n\tbytes   int64','''headers []byte
	payload []byte
	starts []int // only present when payload sizes vary
	width int
	bytes int64''')
a=s.index('func (ri *remoteReadIndex) find(')
z=s.index('// isBlockedCodec',a)
s=s[:a]+'''// residentBytes charges both backing arrays, not map or object overhead.
func (ri *remoteReadIndex) residentBytes() int64 {
	return ri.bytes + int64(cap(ri.starts)) * (strconv.IntSize/8)
}

func (ri *remoteReadIndex) find(off uint64) (remoteReadEntry, bool) {
	n := len(ri.headers)/remoteReadIndexEntry
	lo, hi := 0, n
	for lo < hi {
		m := lo + (hi-lo)/2
		if binary.LittleEndian.Uint64(ri.headers[m*remoteReadIndexEntry:]) < off {
			lo = m+1
		} else {
			hi = m
		}
	}
	if lo == n {
		return remoteReadEntry{}, false
	}
	e := ri.headers[lo*remoteReadIndexEntry:]
	if binary.LittleEndian.Uint64(e) != off {
		return remoteReadEntry{}, false
	}
	at, size := lo*ri.width, ri.width
	if ri.starts != nil {
		at, size = ri.starts[lo], int(binary.LittleEndian.Uint32(e[12:16]))
	}
	return remoteReadEntry{off:off, kind:e[8], data:ri.payload[at:at+size:at+size]}, true
}

'''+s[z:]
a=s.index('\tat := remoteReadIndexHeader + int(count)*remoteReadIndexEntry',s.index('func parseRemoteReadIndex'))
z=s.index('\treturn ri, nil',a)
s=s[:a]+'''	end := remoteReadIndexHeader + int(count)*remoteReadIndexEntry
	ri.headers, ri.payload = b[remoteReadIndexHeader:end:end], b[end:]
	var prev uint64
	at := 0
	for i := 0; i < int(count); i++ {
		e := ri.headers[i*remoteReadIndexEntry:]
		off, kind, size := binary.LittleEndian.Uint64(e), e[8], binary.LittleEndian.Uint32(e[12:16])
		if kind > remoteReadRecord || e[9]|e[10]|e[11] != 0 || i > 0 && off <= prev || uint64(size) > uint64(len(ri.payload)-at) {
			return bad(fmt.Sprintf("bad entry %d", i))
		}
		n := int(size)
		if i == 0 {
			ri.width = n
		} else if ri.starts == nil && n != ri.width {
			ri.starts = make([]int, int(count))
			for j := 0; j < i; j++ {
				ri.starts[j] = j*ri.width
			}
		}
		if ri.starts != nil {
			ri.starts[i] = at
		}
		at += n
		prev = off
	}
	if at != len(ri.payload) {
		return bad("entries do not tile the index")
	}
'''+s[z:]
one('c.used+ri.bytes','c.used+ri.residentBytes()')
one('c.used -= c.m[v].bytes','c.used -= c.m[v].residentBytes()')
one('// parseRemoteReadIndex validates a read index; the entries alias b.',
    '// parseRemoteReadIndex validates a read index; the verified wire aliases b.')
dst.write_text(s)
