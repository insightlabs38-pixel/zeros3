from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
start=s.index('func dwDcoreBuildWIndex(')
end=s.index('type dwDcore_chunkAnchors', start)
a=s[start:end]
def sub(x,y):
    global a
    assert a.count(x)==1,(x,a.count(x))
    a=a.replace(x,y)
sub('x.tshift = 64 - tbits','''x.tshift = 64 - tbits
    packed := ma2393Packed && tbits <= 20''')
sub('found := make([]dwDcore_chunkAnchors, nchunks)','''type anchors struct {
        dwDcore_chunkAnchors
        packed []uint64
    }
    found := make([]anchors, nchunks)''')
sub('ca.h, ca.off = make([]uint64, 0, n), make([]int64, 0, n)','''if packed {
                    ca.packed = make([]uint64, 0, n)
                } else {
                    ca.h, ca.off = make([]uint64, 0, n), make([]int64, 0, n)
                }''')
sub('ca.h, ca.off = append(ca.h, h), append(ca.off, start+i)','''if packed {
                        m := dwDcore_mix64(h)
                        ca.packed = append(ca.packed, (m >> x.tshift)<<44 | ((m >> 8)&0xffffff)<<20 | uint64(i))
                    } else {
                        ca.h, ca.off = append(ca.h, h), append(ca.off, start+i)
                    }''')
sub('for k, h := range found[c].h {','''for _, w := range found[c].packed {
            if x.insertPacked(w>>44, (w>>20)&0xffffff, int64(c)*chunk+int64(w&(chunk-1))) {
                x.Anchors++
            }
        }
        for k, h := range found[c].h {''')
sub('found[c] = dwDcore_chunkAnchors{}','found[c] = anchors{}')
s=s[:start]+'var ma2393Packed bool // experimental arm selector; configured before the build\n\n'+a+s[end:]
i=s.index('func (x *dwDcoreWIndex) insertSeq')
a=s[i:s.index('// pageView',i)]
needle='tag := (m >> 8) & 0xffffff'
assert a.count(needle)==1
a=a.replace(needle,'''tag := (m >> 8) & 0xffffff
    return x.insertPacked(slot, tag, off)
}

func (x *dwDcoreWIndex) insertPacked(slot, tag uint64, off int64) bool {''')
s=s[:i]+a+s[s.index('// pageView',i):]
p.write_text(s)
