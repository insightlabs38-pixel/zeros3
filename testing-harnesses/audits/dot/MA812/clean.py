from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text();a=s.index('func (z *zsSeek) enter(');b=s.index('// windowStart',a);z=s[a:b]
old='for j := sg.block; j < len(f.Blocks); j++ {'
assert z.count(old)==1
z=z.replace(old,'''modelEnd := len(f.Blocks)
	// A proven reach table lets a request that stops before any modeled
	// block omit the model; its prior window would otherwise be empty.
	if z.reach != nil {
		modelEnd = min(modelEnd, sg.block+last-at)
	}
	for j := sg.block; j < modelEnd; j++ {''')
p.unlink();p.write_text(s[:a]+z+s[b:])
