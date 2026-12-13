from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("// spanN is span for each")
s=s[:a]+"""var ma2780BatchMode = os.Getenv("MA2780_BATCH")

"""+s[a:]
a=s.index("func (r *locRun) spanN(")
p=s.index("\n",a)+1
s=s[:p]+"""	if blocks := r.bucketBlocks; blocks != nil {
		switch ma2780BatchMode {
		case "fused":
			for k, sum := range sums {
				b, fp := locRunSplit(sum, r.nb)
				p, j := &blocks[b>>4], b&15
				lo[k], hi[k] = r.spanIn(p.base+uint32(p.end[j]), p.base+uint32(p.end[j+1]), fp)
			}
			return
		case "hoisted":
			var fps [locBatch]uint16
			for k, sum := range sums {
				b, fp := locRunSplit(sum, r.nb)
				p, j := &blocks[b>>4], b&15
				lo[k], hi[k], fps[k] = p.base+uint32(p.end[j]), p.base+uint32(p.end[j+1]), fp
			}
			for k := range sums {
				lo[k], hi[k] = r.spanIn(lo[k], hi[k], fps[k])
			}
			return
		}
	}
"""+s[p:]
Path(sys.argv[2]).write_text(s)
