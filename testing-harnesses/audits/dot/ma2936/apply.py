from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
a,b=src.index("var ma2932SkipNoLive"),src.index("// agRegroupLocked")
w=src[a:b]
w=w.replace("var ma2932Skipped atomic.Uint64","""var ma2932Skipped atomic.Uint64
var ma2936Fast atomic.Bool
var ma2936FastCount atomic.Uint64

func ma2936ValidSeal(b []byte, frameBytes int64) bool {
	if len(b) < agHeaderLen+agFrameOver+agTrailerLen { return false }
	end := int64(len(b)-agTrailerLen)
	footer := b[end:]
	if string(footer[8:]) != agTrailMagic { return false }
	seal := int64(binary.LittleEndian.Uint64(footer[:8]))
	if seal < agHeaderLen || seal > end-agFrameOver || seal-agHeaderLen != frameBytes { return false }
	for at:=int64(agHeaderLen); at<end; {
		kind,_,n,ok:=agParse(b[at:end])
		if !ok { return false }
		if kind==agSealFrame { return at==seal && at+n==end }
		if at>=seal || at+n>seal { return false }
		at+=n
	}
	return false
}""",1)
old="\t\tvar ents []agEnt\n\t\tvar dmg []string"
assert w.count(old)==1
new="""		if ma2936Fast.Load() && live == 0 {
			x.mu.RLock()
			same := g.sealed && x.groups[g.seq] == g && g.live == 0
			bytes := g.frameBytes
			x.mu.RUnlock()
			if same && ma2936ValidSeal(b, bytes) {
				x.mu.RLock()
				stillNone := x.groups[g.seq] == g && g.live == 0
				x.mu.RUnlock()
				if stillNone {
					ma2932Skipped.Add(1)
					ma2936FastCount.Add(1)
					continue
				}
			}
		}
"""
w=w.replace(old,new+old,1)
Path(sys.argv[2]).write_text(src[:a]+w+src[b:])
