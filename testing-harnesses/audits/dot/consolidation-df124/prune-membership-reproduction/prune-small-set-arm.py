from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
i=s.index('func (s *Store) planHistoryRemoval(')
j=s.index('// histPending',i)
t=s[i:j]
a='''		live := map[[32]byte]bool{}
		for _, h := range c.kept {'''
b='''		if len(c.gone) <= len(c.kept)/4 {
			// Sparse removals only need membership for their own digests.
			cur, err := s.objFindCK(c.ck)
			if err != nil {
				c.gone[0] = [32]byte{}
				c.gone = c.gone[:1]
				continue
			}
			live := make(map[[32]byte]bool, len(c.gone))
			for _, sha := range c.gone {
				if sha != ([32]byte{}) { live[sha] = false }
			}
			unseen := len(live)
			if cur != nil {
				if _, ok := live[cur.manifestSHA256]; ok {
					live[cur.manifestSHA256] = true
					unseen--
				}
			}
			for _, h := range c.kept {
				if unseen == 0 { break }
				if found, ok := live[h.manifestSHA256]; ok && !found {
					live[h.manifestSHA256] = true
					unseen--
				}
			}
			gone := c.gone[:0]
			for _, sha := range c.gone {
				if !live[sha] { gone = append(gone, sha) }
			}
			c.gone = gone
			continue
		}
		live := map[[32]byte]bool{}
		for _, h := range c.kept {'''
assert t.count(a)==1
p.write_text(s[:i]+t.replace(a,b)+s[j:])
