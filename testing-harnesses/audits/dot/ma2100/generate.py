from pathlib import Path
import sys
p = Path(sys.argv[1])
s = p.read_text()
a = s.index("func (c *authCtx) prefetchPieces(")
b = s.index("func (c *authCtx) record(", a)
q = s[a:b]
q = q.replace("if c.pf == nil {", "if ma2100Mode.Load()&2 == 0 && c.pf == nil {", 1)
needle = "\t\tbudget += hi - lo\n"
assert q.count(needle) == 1
q = q.replace(needle, needle + "\t\tif c.pf == nil { c.pf = make(chan struct{}, authPrefetchWorkers) }\n")
lookup = "sort.Search(len(q.offs), func(i int) bool { return q.offs[i] > off }) - 1"
assert q.count(lookup) == 1
q = q.replace(lookup, "q.pieceAt(off)").replace("q.offs[i]", "q.pieceOffset(i)")
s = s[:a] + "var ma2100Mode atomic.Int32\n\n" + q + s[b:]
a = s.index("func newPieceSeq(")
b = s.index("type authPinBody", a)
q = s[a:b]
assert q.count("for i, p := range pieces {") == 1
q = q.replace("offs: make([]int64, len(pieces)), ", "")
q = q.replace("for i, p := range pieces {", """if len(pieces) == 1 && ma2100Mode.Load()&1 != 0 {
        q.size = pieces[0].Len
        return q
    }
    q.offs = make([]int64, len(pieces))
    for i, p := range pieces {""")
assert q.count(lookup) == 1
q = q.replace(lookup, "q.pieceAt(off)")
q = q.replace("lo := off - q.offs[i]", "lo := off - q.pieceOffset(i)")
helper = """func (q *pieceSeq) pieceAt(off int64) int {
    if len(q.offs) == 0 {
        if len(q.pieces) == 1 && off >= 0 { return 0 }
        return -1
    }
    return """ + lookup + """
}
func (q *pieceSeq) pieceOffset(i int) int64 {
    if len(q.offs) == 0 { return 0 }
    return q.offs[i]
}

"""
p.write_text(s[:a] + helper + q + s[b:])
