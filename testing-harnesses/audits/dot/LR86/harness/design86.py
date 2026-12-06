#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
assert '"math/bits"' in s
a=s.index("func (s *Store) carryLivePacksOnce(")
b=s.index("\nfunc repackStore(",a)
x=s[a:b]
i=x.index("\t\thaveCopy := make([]bool, len(req))")
j=x.index("\n\t\tif enc.order != nil",i)
orig=x[i:j]
assert "parallelForState(len(req), maintWorkers(), 32" in orig
assert "missing == len(req)" in orig
x=x[:i]+'''		const copyProbeBits = 32
		haveCopy := make([]uint32, (len(req)+copyProbeBits-1)/copyProbeBits)
		// Each probe still gets 32 adjacent records. Its slot is exclusive
		// until all workers join; neighboring workers never set the same word.
		parallelForState(len(haveCopy), maintWorkers(), 1, func() *packHandles { return &packHandles{} }, (*packHandles).close,
			func(h *packHandles, w int) {
				lo := w*copyProbeBits
				var present uint32
				for i:=lo;i<min(len(req),lo+copyProbeBits);i++ {
					var err error
					if dest == nil {
						_, err = s.casReadH(req[i].sum, skip, h)
					} else {
						err = s.copyAtTier(req[i].sum, t, skip)
					}
					if err == nil {present |= uint32(1)<<uint(i-lo)}
				}
				haveCopy[w]=present
			})
		missing:=len(req)
		for _,present:=range haveCopy {missing-=bits.OnesCount32(present)}
		var tneed []compactCandidate
		if missing==len(req) {
			tneed=req
			for _,c:=range req { need=append(need,tieredChunk{c,t}) }
		} else if missing>0 {
			tneed=make([]compactCandidate,0,missing)
			for w,present:=range haveCopy {
				lo:=w*copyProbeBits
				valid:=^uint32(0)
				if n:=len(req)-lo;n<copyProbeBits { valid=(uint32(1)<<uint(n))-1 }
				for pending:=^present&valid;pending!=0;pending&=pending-1 {
					c:=req[lo+bits.TrailingZeros32(pending)]
					tneed=append(tneed,c)
					need=append(need,tieredChunk{c,t})
				}
			}
		}'''+x[j:]
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
