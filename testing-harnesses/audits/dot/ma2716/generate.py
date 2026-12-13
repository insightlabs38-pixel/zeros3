from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) runWhole(');b=s.index('\n}\n',a)+3
v=s[a:b]
Path(sys.argv[3]).write_text('package main\n\nimport("crypto/sha256";"encoding/hex";"fmt";"hash";"math";"slices";"sync")\n\n'+v.replace('func (s *Store) runWhole(', 'func (s *Store) ma2716StockRunWhole('))
def edit(old,new):
 global v
 assert v.count(old)==1,old
 v=v.replace(old,new)
edit('cond := sync.NewCond(&mu)','''// Only the dispatcher waits for completed reads. Only the readers
	// wait for another claim slot; one consumed read frees one slot.
	arrived, claimable := sync.NewCond(&mu), sync.NewCond(&mu)''')
edit('''for !stop && claimed < len(p.reads) && claimed >= consumed+window {
					cond.Wait()''','''for !stop && claimed < len(p.reads) && claimed >= consumed+window {
					claimable.Wait()''')
edit('''data[r], errs[r], ready[r] = d, err, true
				cond.Broadcast()''','''data[r], errs[r], ready[r] = d, err, true
				arrived.Signal()''')
edit('''for !ready[r] {
				cond.Wait()
			}
			consumed = int(r) + 1
			cond.Broadcast()''','''for !ready[r] {
				arrived.Wait()
			}
			consumed = int(r) + 1
			claimable.Signal()''')
edit('''stop = true
	cond.Broadcast()''','''stop = true
	claimable.Broadcast()''')
Path(sys.argv[2]).write_text(s[:a]+v+s[b:])
