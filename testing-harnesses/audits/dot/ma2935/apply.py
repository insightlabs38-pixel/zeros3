from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
a=src.index("type authReachCtx struct {")
b=src.index("// verifyBodiesDeep",a)
s=src[a:b]
def swap(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new,1)
swap("type authReachCtx struct {","""var ma2935Roster atomic.Uint32

type authReachCtx struct {
	mode uint32
	ordered [][32]byte
	fence []int""")
swap("files: map[[32]byte]bool{}, ","")
swap("\n\tif s.authMay() {","""
	a.mode = ma2935Roster.Load()
	if a.mode == 0 { a.files = map[[32]byte]bool{} }
	if s.authMay() {""")
swap("""		for _, f := range list {
			a.files[f] = true
		}""","""		if a.mode == 0 {
			for _, f := range list { a.files[f] = true }
		} else {
			a.ordered = list
			if a.mode == 2 && len(list) >= 4096 {
				a.fence = make([]int, 257)
				cursor := 0
				for hi := range 256 {
					a.fence[hi] = cursor
					for cursor < len(list) && int(list[cursor][0]) == hi { cursor++ }
				}
				a.fence[256] = len(list)
			}
		}""")
swap("// observe reports whether","""func (a *authReachCtx) listed(sha [32]byte) bool {
	if a.mode == 0 { return a.files[sha] }
	v := a.ordered
	if a.fence != nil { i := int(sha[0]); v = v[a.fence[i]:a.fence[i+1]] }
	lo,hi := 0,len(v)
	for lo < hi {
		m := int(uint(lo+hi)>>1)
		d := bytes.Compare(v[m][:],sha[:])
		if d < 0 { lo = m+1 } else if d > 0 { hi = m } else { return true }
	}
	return false
}

// observe reports whether""")
swap("if !a.files[sha] {","if !a.listed(sha) {")
swap("files := slices.SortedFunc(maps.Keys(a.files), func(x, y [32]byte) int { return bytes.Compare(x[:], y[:]) })","""files := a.ordered
	if a.mode == 0 {
		files = slices.SortedFunc(maps.Keys(a.files), func(x, y [32]byte) int { return bytes.Compare(x[:], y[:]) })
	}""")
Path(sys.argv[2]).write_text(src[:a]+s+src[b:])
