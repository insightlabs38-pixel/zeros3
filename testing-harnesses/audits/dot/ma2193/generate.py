from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
a=s.index('type remoteReadIndex struct'); b=s.index('// rawGrid returns',a)
q=s[a:b].replace('entries []remoteReadEntry','entries []remoteReadEntry // fallback for buffers larger than uint32\n raw []byte\n starts []uint32')
s=s[:a]+q+s[b:]
a=s.index('func (ri *remoteReadIndex) find('); b=s.index('// isBlockedCodec reports',a)
q=s[a:b].replace('func (ri *remoteReadIndex) find(off uint64) (remoteReadEntry, bool) {','''// entryCount and entryAt describe the same validated records in both layouts.
func (ri *remoteReadIndex) entryCount() int {
 if ri.raw != nil { return len(ri.starts) }
 return len(ri.entries)
}

func (ri *remoteReadIndex) headerAt(i int) []byte {
 at := remoteReadIndexHeader+i*remoteReadIndexEntry
 return ri.raw[at:at+remoteReadIndexEntry]
}

func (ri *remoteReadIndex) entryAt(i int) remoteReadEntry {
 if ri.raw == nil { return ri.entries[i] }
 e := ri.headerAt(i)
 at := int(ri.starts[i])
 end := at+int(binary.LittleEndian.Uint32(e[12:16]))
 return remoteReadEntry{off:binary.LittleEndian.Uint64(e[:8]),kind:e[8],data:ri.raw[at:end:end]}
}

func (ri *remoteReadIndex) find(off uint64) (remoteReadEntry, bool) {
 if ri.raw != nil {
  lo, hi := 0, len(ri.starts)
  for lo < hi {
   mid := lo+(hi-lo)/2
   if binary.LittleEndian.Uint64(ri.headerAt(mid)[:8]) < off { lo = mid+1 } else { hi=mid }
  }
  if lo != len(ri.starts) && binary.LittleEndian.Uint64(ri.headerAt(lo)[:8]) == off { return ri.entryAt(lo),true }
  return remoteReadEntry{},false
 }''')
s=s[:a]+q+s[b:]
a=s.index('func parseRemoteReadIndex('); b=s.index('// remoteReadIndexes caches',a)
q=s[a:b].replace('''ri.entries = make([]remoteReadEntry, count)
	for i := range ri.entries {''','''if uint64(len(b)) <= uint64(^uint32(0)) {
  // Keep the validated headers in-place and store only each payload's start.
  ri.raw = b
  ri.starts = make([]uint32, int(count))
 } else {
  ri.entries = make([]remoteReadEntry, int(count))
 }
 var prev uint64
 for i := range int(count) {''')
q=q.replace('int(binary.LittleEndian.Uint32(e[12:16]))','binary.LittleEndian.Uint32(e[12:16])')
q=q.replace('off <= ri.entries[i-1].off || n > len(b)-at','off <= prev || uint64(n) > uint64(len(b)-at)')
q=q.replace('''ri.entries[i] = remoteReadEntry{off: off, kind: kind, data: b[at : at+n : at+n]}
		at += n''','''end := at+int(n)
  if ri.raw != nil {
   ri.starts[i] = uint32(at)
  } else {
   ri.entries[i] = remoteReadEntry{off:off,kind:kind,data:b[at:end:end]}
  }
  at,prev=end,off''')
assert 'ri.starts[i] = uint32(at)' in q and 'uint64(n) >' in q
p.write_text(s[:a]+q+s[b:])
p=Path(sys.argv[2]); t=p.read_text()
assert t.count('len(ri.entries)')==2
t=t.replace('len(ri.entries)','ri.entryCount()').replace('ri.entries[0]','ri.entryAt(0)').replace('ri.entries[i-1]','ri.entryAt(i-1)').replace('for i, e := range ri.entries {','for i := range ri.entryCount() {\n e := ri.entryAt(i)')
p.write_text(t)
