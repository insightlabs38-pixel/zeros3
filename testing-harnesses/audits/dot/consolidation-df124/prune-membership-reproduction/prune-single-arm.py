from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
i=s.index('func (s *Store) planHistoryRemoval(')
j=s.index('// histPending',i)
t=s[i:j]
a='''		c := &changes[i]
		live := map[[32]byte]bool{}'''
b='''		c := &changes[i]
		if len(c.gone) == 1 {
			sha := c.gone[0]
			cur, err := s.objFindCK(c.ck)
			switch {
			case err != nil:
				c.gone[0] = [32]byte{} // unknown current root: purge wholesale
			case sha == ([32]byte{}):
				// Preserve the explicit purge sentinel even if a row names it.
			case cur != nil && cur.manifestSHA256 == sha:
				c.gone = c.gone[:0]
			default:
				for _, h := range c.kept {
					if h.manifestSHA256 == sha {
						c.gone = c.gone[:0]
						break
					}
				}
			}
			continue
		}
		live := map[[32]byte]bool{}'''
assert t.count(a)==1
p.write_text(s[:i]+t.replace(a,b)+s[j:])
