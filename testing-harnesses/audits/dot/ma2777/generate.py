from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func ma2768PackBounds(")
b=s.index("func (r *locRun) ma2768Bounds(",a)
s=s[:a]+s[b:]
s=s.replace('var ma2768CompactBoundaries = os.Getenv("MA2768_LAYOUT") == "compact"\n\n','')
s=s.replace("ma2768BucketBlock","locRunBucketBlock").replace("ma2768Blocks","bucketBlocks").replace("ma2768Bounds","bucketBounds")
a=s.index("	r.tbl = make([]uint32, nbk+1)")
b=s.index("	raw = make([]byte, int(np)*locRunPackEntry)",a)
s=s[:a]+"""	ends := raw[r.count*2:]
	canPack := nbk >= 1024 && nbk%16 == 0
	var prev, base uint32
	for b := 1; b <= nbk; b++ {
		end := binary.LittleEndian.Uint32(ends[(b-1)*4:])
		if end < prev || end > uint32(r.count) || !slices.IsSorted(r.fps[prev:end]) {
			return fail(errors.New("bucket table is not monotone"))
		}
		if b&15 == 0 {
			if end-base > 255 {
				canPack = false
			}
			base = end
		}
		prev = end
	}
	if prev != uint32(r.count) {
		return fail(errors.New("bucket table does not cover the rows"))
	}
	if canPack {
		// Write the compact representation directly from validated bytes.
		// Do not allocate a transient dense table for an eligible run.
		r.bucketBlocks = make([]locRunBucketBlock, nbk/16)
		base = 0
		for i := range r.bucketBlocks {
			p := &r.bucketBlocks[i]
			p.base = base
			for j := range 16 {
				end := binary.LittleEndian.Uint32(ends[(i*16+j)*4:])
				p.end[j+1] = uint8(end-base)
			}
			base += uint32(p.end[16])
		}
	} else {
		r.tbl = make([]uint32, nbk+1)
		for b := 1; b <= nbk; b++ {
			r.tbl[b] = binary.LittleEndian.Uint32(ends[(b-1)*4:])
		}
	}
"""+s[b:]
old="""	if ma2768CompactBoundaries {
		if q := ma2768PackBounds(r.tbl); q != nil {
			r.bucketBlocks, r.tbl = q, nil
		}
	}
"""
assert s.count(old)==1
s=s.replace(old,"")
assert "ma2768" not in s
Path(sys.argv[2]).write_text(s)
