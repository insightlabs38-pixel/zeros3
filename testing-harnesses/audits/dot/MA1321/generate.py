from pathlib import Path
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
a=s.index('func (s *Store) planHistoryRemoval(')
b=s.index('// histPending',a)
s=s[a:b]
def rep(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
rep('planHistoryRemoval(', 'ma1321PlanHistoryRemoval(')
rep('gone [][32]byte // manifest digests of the removed rows (DF50 precise purge)','lo, hi int // offsets into frame-owned removed digest storage')
rep('var changes []change','var changes []change\n var digests [][32]byte')
rep('var gone [][32]byte','lo := len(digests)')
rep('gone = append(gone, h.manifestSHA256)','digests = append(digests, h.manifestSHA256)')
rep('change{ck, kept, gone}', 'change{ck, kept, lo, len(digests)}')
rep('c.gone = [][32]byte{{}}','digests[c.lo] = [32]byte{}\n c.hi = c.lo + 1')
rep('gone := c.gone[:0]\n\t\tfor _, sha := range c.gone {','orig := digests[c.lo:c.hi]\n gone := orig[:0]\n for _, sha := range orig {')
rep('c.gone = gone','c.hi = c.lo + len(gone)')
rep('range c.gone','range digests[c.lo:c.hi]')
(p/'src/ma1321_trial_test.go').write_text('package main\n\n'+s)
