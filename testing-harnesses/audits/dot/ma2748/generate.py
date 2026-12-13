from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) agAppendHooks(')
b=s.index('\n}\n',a)+3
v=s[a:b]
x='''	x := &s.auth.ag
	for len(frames) > 0 {'''
y='''	x := &s.auth.ag
	// agWrite is synchronous and apply copies entries into its own
	// index. Retain owned backing arrays across groups in this append.
	var buf []byte
	var ents []agEnt
	for len(frames) > 0 {'''
assert v.count(x)==1
v=v.replace(x,y)
x='''		var buf []byte
		var ents []agEnt
		off := g.end'''
y='''		buf, ents = buf[:0], ents[:0]
		off := g.end
		if len(frames) > 1 {
			rows, size := agAppendCapacity(frames, off, agTargetBytes)
			buf, ents = slices.Grow(buf, size), slices.Grow(ents, rows)
		}'''
assert v.count(x)==1
v=v.replace(x,y)
helper='''// agAppendCapacity returns a capacity hint for validated framed bytes.
// The append loop still parses input and decides all boundaries itself.
func agAppendCapacity(frames [][]byte, off, target int64) (rows, size int) {
	for _, frame := range frames {
		if rows > 0 && off+int64(len(frame)) > target {
			break
		}
		rows++
		size += len(frame)
		off += int64(len(frame))
	}
	return
}

'''
i=s.rindex('// agAppendHooks is agAppend',0,a)
Path(sys.argv[2]).write_text(s[:i]+helper+s[i:a]+v+s[b:])
