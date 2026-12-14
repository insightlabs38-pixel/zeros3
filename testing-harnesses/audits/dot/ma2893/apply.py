from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) agRewrite(');b=s.index('// agRegroupLocked',a)
x=s[a:b]
k='\t\tb, err := io.ReadAll(io.NewSectionReader(g.f, 0, g.end))'
assert x.count(k)==1
x=x.replace(k,'''		x.mu.RLock()
		live := g.live
		reuse := ma2893Scratch.Load() && g.end > 0 && g.end <= 8<<20 && live >= 0 && live <= g.end/2
		x.mu.RUnlock()
		var b, owned []byte
		var err error
		if reuse {
			reusable = slices.Grow(reusable[:0], int(g.end))[:int(g.end)]
			_, err = io.ReadFull(io.NewSectionReader(g.f, 0, g.end), reusable)
			b = reusable
			owned = make([]byte, 0, int(live))
			ma2893Victims.Add(1)
		} else {
			b, err = io.ReadAll(io.NewSectionReader(g.f, 0, g.end))
		}''',1)
k='\t\t\tframes = append(frames, b[e.loc.off:e.loc.off+e.loc.n])'
assert x.count(k)==1
x=x.replace(k,'''			frame := b[e.loc.off:e.loc.off+e.loc.n]
			if reuse {
				start := len(owned)
				owned = append(owned, frame...)
				frame = owned[start:len(owned):len(owned)]
			}
			frames = append(frames, frame)''',1)
i=x.index('\n\tfor _, g := range victims',x.index('var frames'))
x=x[:i]+'\n\tvar reusable []byte'+x[i:]
Path(sys.argv[2]).write_text(s[:a]+'var ma2893Scratch atomic.Bool\nvar ma2893Victims atomic.Uint64\n\n'+x+s[b:])
