#!/usr/bin/env python3
from pathlib import Path
import sys
gated = len(sys.argv)>3 and sys.argv[3]=="gated"
root=Path(sys.argv[1]).read_text()
out=Path(sys.argv[2])
old=root
def only(a,b):
 global root
 assert root.count(a)==1,(a,root.count(a))
 root=root.replace(a,b)
only("""	readMemo    rgReadMemo         // DF17: modeled read costs by dependency-closure selection""", """	readMemo    rgReadMemo         // DF17: modeled read costs by dependency-closure selection
	partSigNodes []int32
	partSigBytes []byte""")
only("""	nodes := slices.Clone(part)
	slices.SortFunc(nodes, func(a, b int32) bool""".replace("bool","int"),"""	// solve owns this graph's search state. Use only bounded scratch,
	// and do not retain exceptional wide partitions across the pass.
	nodes := append(g.partSigNodes[:0], part...)
	if cap(nodes) <= 16<<10 {
		g.partSigNodes = nodes[:0]
	} else {
		g.partSigNodes = nil
	}
	slices.SortFunc(nodes, func(a, b int32) int""")
only("""	w := rgPW{b: append(g.pc.params[:], pol...)}
	w.b = fmt.Appendf(w.b, "%v|%d|%v|", g.model, g.block, g.grouped)""","""	w := rgPW{b: append(append(g.partSigBytes[:0], g.pc.params[:]...), pol...)}
	w.b = fmt.Appendf(w.b, "%v|%d|%v|", g.model, g.block, g.grouped)""")
only("""	return g.pc.key('S', w.b), true
}""","""	sig = g.pc.key('S', w.b)
	if cap(w.b) <= 256<<10 {
		g.partSigBytes = w.b[:0]
	} else {
		g.partSigBytes = nil
	}
	return sig, true
}""")
if gated:
 only("""	nodes := append(g.partSigNodes[:0], part...)
	if cap(nodes) <= 16<<10 {
		g.partSigNodes = nodes[:0]
	} else {
		g.partSigNodes = nil
	}""","""	reuse := len(part) <= 1024
	var nodes []int32
	var buf []byte
	if reuse {
		nodes = append(g.partSigNodes[:0], part...)
		g.partSigNodes = nodes[:0]
		buf = g.partSigBytes[:0]
	} else {
		nodes = slices.Clone(part)
	}""")
 only("append(append(g.partSigBytes[:0], g.pc.params[:]...), pol...)","append(append(buf, g.pc.params[:]...), pol...)")
 only("""	if cap(w.b) <= 256<<10 {
		g.partSigBytes = w.b[:0]
	} else {
		g.partSigBytes = nil
	}""","""	if reuse {
		if cap(w.b) <= 256<<10 {
			g.partSigBytes = w.b[:0]
		} else {
			g.partSigBytes = nil
		}
	}""")
out.write_text(root)
