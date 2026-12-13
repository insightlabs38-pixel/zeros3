from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def replace_in(fn,old,new):
    global s
    a=s.index(fn)
    b=s.index("\n}\n",a)+3
    p=s[a:b]
    assert p.count(old)==1, (fn,old)
    s=s[:a]+p.replace(old,new)+s[b:]

a=s.index("// locRun is one open run.")
s=s[:a]+"""// ma2768BucketBlock encodes sixteen buckets by one uint32
// base and sixteen cumulative endpoint deltas.
type ma2768BucketBlock struct {
	base uint32
	end [16]uint8
}

var ma2768CompactBoundaries = os.Getenv("MA2768_LAYOUT") == "compact"

func ma2768PackBounds(tbl []uint32) []ma2768BucketBlock {
	n := len(tbl)-1
	if n < 1024 || n%16 != 0 {
		return nil
	}
	for b := 0; b < n; b+=16 {
		if tbl[b+16]-tbl[b] > 255 {
			return nil
		}
	}
	g := make([]ma2768BucketBlock,n/16)
	for i := range g {
		b := i*16
		g[i].base = tbl[b]
		for j := range 16 {
			g[i].end[j] = uint8(tbl[b+j+1]-tbl[b])
		}
	}
	return g
}

func (r *locRun) ma2768Bounds(b uint32) (uint32,uint32) {
	if r.ma2768Blocks == nil {
		return r.tbl[b],r.tbl[b+1]
	}
	grp, k := &r.ma2768Blocks[b>>4], b&15
	lo := grp.base
	if k != 0 {
		lo += uint32(grp.end[k-1])
	}
	return lo, grp.base+uint32(grp.end[k])
}

"""+s[a:]
replace_in("type locRun struct {","\ttbl      []uint32 // tbl[b+1] is the end of bucket b",
           "\ttbl      []uint32 // tbl[b+1] is the end of bucket b\n\tma2768Blocks []ma2768BucketBlock")
replace_in("func (r *locRun) residentBytes()","int64(len(r.tbl))*4","(int64(len(r.tbl))*4 + int64(len(r.ma2768Blocks))*20)")
replace_in("func openLocRun(","\tr.mapRows()","""	if ma2768CompactBoundaries {
		if q := ma2768PackBounds(r.tbl); q != nil {
			r.ma2768Blocks, r.tbl = q, nil
		}
	}
	r.mapRows()""")
replace_in("func (r *locRun) spanN(","lo[k], hi[k], fps[k] = r.tbl[b], r.tbl[b+1], fp","lo[k], hi[k] = r.ma2768Bounds(b)\n\t\tfps[k] = fp")
replace_in("func (r *locRun) span(","return r.spanIn(r.tbl[b], r.tbl[b+1], fp)","lo, end := r.ma2768Bounds(b)\n\treturn r.spanIn(lo,end,fp)")
replace_in("func (r *locRun) checkRow(","if i >= uint32(r.count) || r.fps[i] != fp || i < r.tbl[b] || i >= r.tbl[b+1] {","lo,end := r.ma2768Bounds(b)\n\tif i >= uint32(r.count) || r.fps[i] != fp || i < lo || i >= end {")
Path(sys.argv[2]).write_text(s)
