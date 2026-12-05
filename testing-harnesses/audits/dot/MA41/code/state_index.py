"""Index immutable predecessor origins, not mutable entropy tables."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def x(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a)
 s=s.replace(a,b)
x('type zsSeek struct {','''type zsStateOrigins struct {
	tree int32
	tab [3]int32
}

type zsSeek struct {
	origins []zsStateOrigins // first fallback and everything after it use checked baseline scan''')
x('z.cost = int64(len(skel))*3 + 56*int64(len(segs)) + 48*int64(len(units)) + 8*int64(len(reach)) + 4096','''z.cost = int64(len(skel))*3 + 56*int64(len(segs)) + 48*int64(len(units)) + 8*int64(len(reach)) + 4096
	if len(segs) >= 64 {
		z.prepareOrigins()
		z.cost += int64(len(z.origins))*16
	}''')
anchor='func boolInt(b bool) int {'
x(anchor,'''// prepareOrigins records only indices; it does not publish mutable decoder tables.
func (z *zsSeek) prepareOrigins() {
	z.origins = make([]zsStateOrigins, len(z.segs))
	prev := zsStateOrigins{tree: -2}
	for i, g := range z.segs {
		if g.block == -1 {
			prev = zsStateOrigins{tree: -1, tab: [3]int32{-1, -1, -1}}
			continue
		}
		if g.block < 0 {
			continue
		}
		z.origins[i] = prev
		k := &z.s.Frames[g.frame].Blocks[g.block]
		if k.Type == repZSBlockFallback {
			prev.tree = -2 // its actual compressed bytes own the state
			continue
		}
		if prev.tree == -2 || k.Type != repZSBlockCompressed {
			continue
		}
		if k.LitMode == repZSlitComp {
			prev.tree = int32(g.block)
		}
		if k.NSeq > 0 {
			for t := range prev.tab {
				if k.Modes>>uint(6-2*t)&3 != 3 {
					prev.tab[t] = int32(g.block)
				}
			}
		}
	}
}

'''+anchor)
a=s.index('func (z *zsSeek) state(')
b=s.index('func repGTdeltaVarint(',a)
part=s[a:b]
k='''for j := 0; j < sg.block; j++ {'''
assert part.count(k)==1
part=part.replace(k,'''if z.origins != nil {
		o := z.origins[base+sg.block]
		if o.tree != -2 {
			tree = int(o.tree)
			for i, x := range o.tab { def[i] = int(x) }
			err := apply()
			return st, err
		}
	}
	'''+k,1)
s=s[:a]+part+s[b:]
Path(sys.argv[2]).write_text(s)
