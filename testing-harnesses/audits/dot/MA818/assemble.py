from pathlib import Path
base=Path(__file__).parent.parent
p=base/'ma818/source/zeros3.go'
s=(base/'ma809/source/zeros3.go').read_text()
a=s.index('func (z *zsSeek) enter(');b=s.index('// windowStart',a);z=s[a:b]
old='for j := sg.block; j < len(f.Blocks); j++ {'
repl='''modelEnd := len(f.Blocks)
	// A proven reach table lets a request that stops before any modeled
	// block omit the model; its prior window would otherwise be empty.
	if z.reach != nil {
		modelEnd = min(modelEnd, sg.block+last-at)
	}
	for j := sg.block; j < modelEnd; j++ {'''
assert z.count(old)==1
w=(base/'ma812/source/zeros3.go').read_text()
assert w.count(repl)==1
p.unlink();p.write_text(s[:a]+z.replace(old,repl)+s[b:])
