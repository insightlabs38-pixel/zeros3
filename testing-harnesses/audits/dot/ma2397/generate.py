from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();i=s.index('func dwDcoreBuildWIndex(');j=s.index('type dwDcore_chunkAnchors',i);a=s[i:j]
def sub(x,y):
    global a
    assert a.count(x)==1,(x,a.count(x))
    a=a.replace(x,y)
sub('x.tshift = 64 - tbits','''x.tshift = 64 - tbits
    // Chunk-local offsets need 20 bits. With the original 24-bit tag, at
    // most 20 bits remain for the home slot. Wider tables keep raw anchors.
    packed := tbits <= 20''')
sub('ca.h, ca.off = make([]uint64, 0, n), make([]int64, 0, n)','''ca.h = make([]uint64, 0, n)
                    if !packed { ca.off = make([]int64, 0, n) }''')
sub('ca.h, ca.off = append(ca.h, h), append(ca.off, start+i)','''if packed {
                        m := dwDcore_mix64(h)
                        ca.h = append(ca.h, (m >> x.tshift)<<44 | ((m >> 8)&0xffffff)<<20 | uint64(i))
                    } else {
                        ca.h, ca.off = append(ca.h, h), append(ca.off, start+i)
                    }''')
sub('''		for k, h := range found[c].h {
			if x.insertSeq(h, found[c].off[k]) {
				x.Anchors++
			}
		}''','''        if packed {
            for _, w := range found[c].h {
                if x.insertAnchor(w>>44, (w>>20)&0xffffff, int64(c)*chunk+int64(w&(chunk-1))) {
                    x.Anchors++
                }
            }
        } else {
            for k, h := range found[c].h {
                if x.insertSeq(h, found[c].off[k]) {
                    x.Anchors++
                }
            }
        }''')
s=s[:i]+a+s[j:]
i=s.index('func (x *dwDcoreWIndex) insertSeq');j=s.index('// pageView',i);a=s[i:j]
sub('tag := (m >> 8) & 0xffffff','''tag := (m >> 8) & 0xffffff
    return x.insertAnchor(slot, tag, off)
}

func (x *dwDcoreWIndex) insertAnchor(slot, tag uint64, off int64) bool {''')
p.write_text(s[:i]+a+s[j:])
