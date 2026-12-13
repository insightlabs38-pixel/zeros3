from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) agAppendHooks(')
b=s.index('\n}\n',a)+3
v=s[a:b]
x='''	x := &s.auth.ag
	for len(frames) > 0 {'''
y='''	x := &s.auth.ag
	var bufReuse []byte
	var entReuse []agEnt
	for len(frames) > 0 {'''
assert v.count(x)==1
v=v.replace(x,y)
x='''		var ents []agEnt
		off := g.end
		for len(frames) > 0'''
y='''		var ents []agEnt
		off := g.end
		if ma2744Reuse {
			buf, ents = bufReuse[:0], entReuse[:0]
		}
		if ma2744Presize && len(frames) > 1 {
			n, bytes := ma2744WindowCapacity(frames, off, agTargetBytes)
			buf, ents = slices.Grow(buf, bytes), slices.Grow(ents, n)
		}
		for len(frames) > 0'''
assert v.count(x)==1
v=v.replace(x,y)
x='''		x.appending = false
		x.mu.Unlock()
		if pub {'''
y='''		x.appending = false
		x.mu.Unlock()
		if ma2744Reuse {
			// agWrite returned and apply copied every entry by value.
			bufReuse, entReuse = buf, ents
		}
		if pub {'''
assert v.count(x)==1
v=v.replace(x,y)
helper='''var ma2744Mode = os.Getenv("MA2744_MODE")
var ma2744Reuse = ma2744Mode == "reuse" || ma2744Mode == "both"
var ma2744Presize = ma2744Mode == "presize" || ma2744Mode == "both"

// A capacity hint from lengths only. The existing parsed loop still
// makes every window and entry decision exactly as before.
func ma2744WindowCapacity(frames [][]byte, off, target int64) (n, bytes int) {
	for _, frame := range frames {
		if n > 0 && off+int64(len(frame)) > target {
			break
		}
		n++
		bytes += len(frame)
		off += int64(len(frame))
	}
	return
}

'''
Path(sys.argv[2]).write_text(s[:a]+helper+v+s[b:])
