from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) verifyBodiesDeep(');b=s.index('// bodyProofBytes is',a);t=s[a:b]
before='defer ctx.close()'
after='''defer func() {
			ctx.close()
			if ma2605GateAtClose != nil {
				held.mu.Lock()
				used := held.used
				held.mu.Unlock()
				ma2605GateAtClose(used)
			}
		}()'''
assert t.count(before)==1
Path(sys.argv[2]).write_text(s[:a]+'var ma2605GateAtClose func(int64)\n\n'+t.replace(before,after)+s[b:])
