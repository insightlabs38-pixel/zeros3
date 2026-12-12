from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (f *packFile) startWindow(');b=s.index('\n// release cancels',a)
f=s[a:b]
x='size := min(win, f.body.side.Size-off)'
assert f.count(x)==1
f=f.replace(x,'''size := min(win, f.body.side.Size-off)
	if f.seed && ma2467Align {
		alt := ma2467SeedSize(f.body.side.Offset,off,f.body.side.Size,win,remotePageBytes)
		if alt != size { ma2467Adjust.Add(1) }
		size=alt
	}''')
helper='''
var ma2467Align bool
var ma2467Adjust atomic.Uint64

// Align interior boundaries to the object's shared page grid when doing so
// does not add a request. First/last partial pages still obey stock seeding.
func ma2467SeedSize(base,off,total,win,page int64) int64 {
	left:=total-off
	size:=min(win,left)
	if size>0&&left>win&&win%page==0 {
		tail:=(base+off+size)%page
		slack:=(win-left%win)%win
		if tail<=slack {size-=tail}
	}
	return size
}
'''
p.write_text(s[:a]+helper+f+s[b:])
