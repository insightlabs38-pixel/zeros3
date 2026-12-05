#!/usr/bin/env python3
"""Skip hash cycles only after one verified complete cycle makes no insertions."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func (x *dwDcoreIndex) indexBase(")
b=s.index("\n// insertMixed",a)
z=s[a:b]
target="\th := x.hash0(b)"
assert z.count(target)==1
z=z.replace(target,'''	if p := dwDcoreAnchorPeriod(b); p != 0 && len(b)-w+1 >= 2*p {
		x.indexPeriodicBase(bi, b, p)
		return
	}
'''+target)
z+='''
// dwDcoreAnchorPeriod checks one candidate, not 128 full-source comparisons.
// The complete byte comparison is essential: a repeated prefix is not proof.
func dwDcoreAnchorPeriod(b []byte) int {
	if len(b) < 4096 { return 0 }
	head := b[:512]
	for p:=1; p<=128; p++ {
		if bytes.Equal(head[p:], head[:len(head)-p]) {
			if bytes.Equal(b[p:], b[:len(b)-p]) { return p }
			break
		}
	}
	return 0
}

func (x *dwDcoreIndex) indexPeriodicBase(bi int, b []byte, period int) {
	w, vs := x.p.Window, x.starts[bi]
	total := len(b)-w+1
	h := x.hash0(b)
	var mixed [128]uint64
	var offsets [128]int
	n := 0
	for j:=0;j<period;j++ {
		if x.sampled(h) {
			mixed[n], offsets[n] = dwDcore_mix64(h), j
			n++
		}
		if j+1<period { h=dwDcore_rollNext(h,b[j],b[j+w],w) }
	}
	for i:=0; i+period<=total; i+=period {
		before := x.Anchors
		for j:=0;j<n;j++ { x.insertM(mixed[j],vs+int64(i+offsets[j])) }
		if x.Anchors == before {
			// The table was not changed, so every subsequent request against
			// this same cycle must drop. The prefix of the final partial
			// cycle also sees exactly that unchanged table.
			rem:=total-i-period
			x.Dropped += (rem/period)*n
			for j:=0;j<n&&offsets[j]<rem%period;j++ { x.Dropped++ }
			return
		}
	}
	tail := total-total%period
	for j:=0;j<n&&offsets[j]<total-tail;j++ { x.insertM(mixed[j],vs+int64(tail+offsets[j])) }
}
'''
Path(sys.argv[2]).write_text(s[:a]+z+s[b:])
