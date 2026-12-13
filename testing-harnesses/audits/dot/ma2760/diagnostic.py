from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) agCompact(')
b=s.index('\n}\n',a)+3
v=s[a:b]
i=v.index('\tx.mu.RLock()\n\tvar victims []*agGroup')
j=v.index('\n\tif len(victims) > 0 {',i)
old=v[i:j]
assert 'g.live == g.frameBytes' in old
v=v[:i]+'''	x.mu.RLock()
	selectAt := time.Now()
	var victims []*agGroup
	shouldRewrite := func(g *agGroup) bool {
		if !g.sealed {
			return false
		}
		if agCompactLive <= 1 && !g.hasTomb && g.frameBytes > 0 &&
			g.live == g.frameBytes && g.frameBytes >= agTargetBytes-agHeaderLen {
			return false
		}
		return float64(g.live) < agCompactLive*float64(g.end-agHeaderLen)
	}
	work := !ma2760Fast
	if ma2760Fast {
		// No ordering is needed just to prove nothing is eligible.
		damaged := 0
		for _, g := range x.groups {
			if len(g.damaged) > 0 {
				damaged++
			} else if shouldRewrite(g) {
				work = true
				break
			}
		}
		if !work {
			rep.DamagedRetained += damaged
		}
	}
	if work {
		// Put the original sorted path back when a victim exists.
		for _, q := range slices.Sorted(maps.Keys(x.groups)) {
			g := x.groups[q]
			if len(g.damaged) > 0 {
				rep.DamagedRetained++
				continue
			}
			if shouldRewrite(g) {
				victims = append(victims, g)
			}
		}
	}
	ma2760SelectNS.Add(time.Since(selectAt).Nanoseconds())
	x.mu.RUnlock()'''+v[j:]
i=s.rindex('// agCompact regroups',0,a)
Path(sys.argv[2]).write_text(s[:i]+'''var ma2760Fast = os.Getenv("MA2760_MODE") == "fast"
var ma2760SelectNS atomic.Int64

'''+s[i:a]+v+s[b:])
