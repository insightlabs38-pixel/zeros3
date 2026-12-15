from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
q='''	t := append(append(j.prevTail[:0:0], j.prevTail...), frames...)
	j.prevTail = t[max(0, len(t)-txnTailBytes):]'''
assert s.count(q)==1
s=s.replace(q,'''	j.prevTail = txnNextTail(j.prevTail,frames)''')
i=s.index("\n// appendFramesWith is appendFrames")
s=s[:i]+'''
// txnNextTail owns exactly the suffix needed by the next publication unit.
// Never retain the new frame buffer, which can be much larger.
func txnNextTail(prev,frames []byte)[]byte {
    if len(frames)>=txnTailBytes{return slices.Clone(frames[len(frames)-txnTailBytes:])}
    if prev==nil && len(frames)==0 {return nil}
    prev=prev[max(0,len(prev)-(txnTailBytes-len(frames))):]
    tail:=make([]byte,len(prev)+len(frames))
    copy(tail,prev)
    copy(tail[len(prev):],frames)
    return tail
}
'''+s[i:]
b.write_text(s)
