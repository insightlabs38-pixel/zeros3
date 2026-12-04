"""Create one search ablation against the frozen ZeroS3 source."""
from pathlib import Path
import sys
p=Path("zeros3.go")
s=p.read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
mode=sys.argv[1]
assert mode in ("depth8","long8","long16")
# Keep the allocation repair common across all builds via the archived MA6 patch.
if mode in ("depth8","long8"):
    edit("e := &lzrcEncoder{Depth: 16, Nice: 48}", "e := &lzrcEncoder{Depth: 8, Nice: 48}")
if mode.startswith("long"):
    edit("dictHeads           [3][]int32", "dictHeads           [3][]int32\n long, dictLong []int32")
    edit("e.reset()\n\treturn e\n}\n\nfunc lzrcH3", "e.long, e.dictLong = make([]int32, 1<<14), make([]int32, 1<<14)\n e.reset()\n\treturn e\n}\n\nfunc lzrcH3")
    edit("// setDict primes the coder", """// lzrcH6 indexes a bounded exact-prefix candidate; bytes are always checked.
func lzrcH6(b []byte) uint32 {
 x := uint64(binary.LittleEndian.Uint32(b)) | uint64(binary.LittleEndian.Uint16(b[4:]))<<32
 return uint32((x*0x9e3779b97f4a7c15) >> 50)
}

// setDict primes the coder""")
    edit("e.chain = slices.Grow(e.chain[:0], len(dict))[:len(dict)]","clear(e.long)\n e.chain = slices.Grow(e.chain[:0], len(dict))[:len(dict)]")
    edit("copy(e.dictHeads[2], e.head4)", "copy(e.dictHeads[2], e.head4)\n copy(e.dictLong,e.long)")
    edit("copy(e.head4, e.dictHeads[2])", "copy(e.head4, e.dictHeads[2])\n copy(e.long,e.dictLong)")
    edit("e.head2[s2], e.head3[s3], e.head4[s4] = v, v, v","e.head2[s2], e.head3[s3], e.head4[s4] = v, v, v\n if len(b) >= 6 { e.long[lzrcH6(b)] = v }")
    edit("""	e.insert(i)
	// Keep the scratch base.""", """	// One high-specificity fallback after the incumbent chain. Do not add
	// a match that only ties the incumbent; the parser consumes increasing lengths.
	if best < limit && limit >= 6 {
		slot := lzrcH6(b)
		v := e.long[slot]
		if v > int32(e.dict) {
			if v <= e.gen+int32(e.dict) { v = e.dictLong[slot] } else { v -= e.gen }
		}
		if v > 0 && int(v) <= i {
			j := int(v)-1
			if w[j+best] == b[best] {
				if n := lzrcCommon(w[j:], b, limit); n >= 6 && n > best {
					ms=append(ms, lzrcMatch{uint32(n),uint32(i-j)})
				}
			}
		}
	}
	e.insert(i)
	// Keep the scratch base.""")
p.write_text(s)
