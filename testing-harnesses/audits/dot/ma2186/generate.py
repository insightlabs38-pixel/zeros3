from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('type remoteReadIndex struct');b=s.index('// rawGrid returns',a);q=s[a:b]
old='entries []remoteReadEntry'
assert q.count(old)==1
q=q.replace(old,old+'''
    raw []byte
    starts []uint32
    search []uint64
    stride int
    count int''')
s=s[:a]+q+s[b:]
a=s.index('func (ri *remoteReadIndex) find(');b=s.index('// isBlockedCodec reports',a);q=s[a:b]
sig='func (ri *remoteReadIndex) find(off uint64) (remoteReadEntry, bool) {'
assert q.count(sig)==1
q=q.replace(sig,sig+'''
    if ri.raw!=nil {
        lo,hi:=0,ri.count
        row:=func(i int) []byte { return ri.raw[remoteReadIndexHeader+i*remoteReadIndexEntry:] }
        value:=func(i int) uint64 {
            if len(ri.search)!=0 {return ri.search[i]}
            return binary.LittleEndian.Uint64(row(i))
        }
        for lo<hi {
            mid:=lo+(hi-lo)/2
            if value(mid)<off {lo=mid+1} else {hi=mid}
        }
        if lo==ri.count||value(lo)!=off {return remoteReadEntry{},false}
        at:=int(ri.starts[lo/ri.stride])
        for k:=(lo/ri.stride)*ri.stride; k<lo; k++ {
            at+=int(binary.LittleEndian.Uint32(row(k)[12:16]))
        }
        e:=row(lo)
        end:=at+int(binary.LittleEndian.Uint32(e[12:16]))
        return remoteReadEntry{off:off,kind:e[8],data:ri.raw[at:end:end]},true
    }''')
s=s[:a]+q+s[b:]
a=s.index('func parseRemoteReadIndex(');b=s.index('// remoteReadIndexes caches',a);q=s[a:b]
old='''ri.entries = make([]remoteReadEntry, count)
	for i := range ri.entries {'''
assert q.count(old)==1
q=q.replace(old,'''mode:=ma2186Mode.Load()
    ri.count=int(count)
    if mode!=0 && uint64(len(b))<=uint64(^uint32(0)) {
        ri.raw=b
        ri.stride=1
        if mode==3 {ri.stride=8}
        ri.starts=make([]uint32,(ri.count+ri.stride-1)/ri.stride)
        if mode==2 {ri.search=make([]uint64,ri.count)}
    } else {
        ri.entries=make([]remoteReadEntry,count)
    }
    var prev uint64
    for i:=range ri.count {''')
q=q.replace('i > 0 && off <= ri.entries[i-1].off','i > 0 && off <= prev')
old='ri.entries[i] = remoteReadEntry{off: off, kind: kind, data: b[at : at+n : at+n]}'
assert q.count(old)==1
q=q.replace(old,'''prev=off
        if ri.raw!=nil {
            if i%ri.stride==0 {ri.starts[i/ri.stride]=uint32(at)}
            if len(ri.search)!=0 {ri.search[i]=off}
        } else {
            ri.entries[i]=remoteReadEntry{off:off,kind:kind,data:b[at:at+n:at+n]}
        }''')
p.write_text(s[:a]+q+s[b:]+'\nvar ma2186Mode atomic.Int32\n')
