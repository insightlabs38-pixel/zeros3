from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]); s=a.read_text()
begin=s.index('func xdLZRCRecode('); end=s.index('\n// xdLZRCDecodeNS',begin)
v=s[begin:end]
old='''		z := xdLZRCPayload(prog, dict, len(body))
		if z == nil {
			continue
		}
		us := xdLZRCDecodeNS * float64(len(prog)) / 1000
		if float64(len(body)-len(z)) < us*(whole+sparse*float64(f.span)/float64(max(h.size, 1))) {'''
new='''		us := xdLZRCDecodeNS * float64(len(prog)) / 1000
		required := us*(whole+sparse*float64(f.span)/float64(max(h.size, 1)))
		below := len(body)
		if ma3472Bound.Load() {
			below = ma3472Below(below, required)
			if below == 0 {
				continue
			}
		}
		z := xdLZRCPayload(prog, dict, below)
		if z == nil {
			continue
		}
		if float64(len(body)-len(z)) < required {'''
assert v.count(old)==1
b.write_text(s[:begin]+'''var ma3472Bound atomic.Bool

// Preserve strict size reduction and the original read-cost acceptance predicate.
// !(required > 1) preserves the original behavior for NaN, too.
// Delta frames are far smaller than 2^53, so integer byte counts are exact.
func ma3472Below(body int, required float64) int {
	if !(required > 1) { return body }
	if required >= float64(body) { return 0 }
	return body - int(math.Ceil(required)) + 1
}

'''+v.replace(old,new)+s[end:])
