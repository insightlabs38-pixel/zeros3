from pathlib import Path
import sys

src,dst=map(Path,sys.argv[1:])
s=src.read_text()
start=s.index("func (ri *remoteReadIndex) find(")
stop=s.index("// isBlockedCodec",start)
dst.write_text(s[:start]+'''func (ri *remoteReadIndex) find(off uint64) (remoteReadEntry, bool) {
	lo, hi := 0, len(ri.entries)
	for lo < hi {
		mid := lo + (hi-lo)/2
		key := ri.entries[mid].off
		if key < off {
			lo = mid + 1
		} else if key > off {
			hi = mid
		} else {
			return ri.entries[mid], true
		}
	}
	return remoteReadEntry{}, false
}

'''+s[stop:])
