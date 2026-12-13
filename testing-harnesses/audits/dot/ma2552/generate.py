from pathlib import Path
import re,sys
p,q,t=map(Path,sys.argv[1:])
s=p.read_text()
m=re.search(r'(?m)^func \(s \*Store\) runWhole\(.*?^\}',s,re.S|re.M)
old=m[0]
x=old
def repl(a,b):
 global x
 assert x.count(a)==1,a[:90]
 x=x.replace(a,b,1)
repl('''	data := make([][]byte, len(p.reads))
	errs := make([]error, len(p.reads))
	left := slices.Clone(p.uses)''','''	nslots, once := wholeRunReadSlots(p, workers)
	data := make([][]byte, nslots)
	errs := make([]error, nslots)
	var left []int32
	if !once {
		left = slices.Clone(p.uses)
	}
	slotOf := func(r int32) int {
		if once {
			return int(r) % nslots
		}
		return int(r)
	}''')
repl('''			r := p.seqR[q]
			if r == next {
				pre.at(tbl, p, int(r))
				data[r], errs[r] = s.casReadH(tbl.keys[p.reads[r]], nil, h)
				next++
			}
			feed(int(j), data[r], errs[r])
			if left[r]--; left[r] == 0 {
				data[r] = nil
			}''','''			r := p.seqR[q]
			k := slotOf(r)
			if r == next {
				pre.at(tbl, p, int(r))
				data[k], errs[k] = s.casReadH(tbl.keys[p.reads[r]], nil, h)
				next++
			}
			feed(int(j), data[k], errs[k])
			if once {
				data[k], errs[k] = nil, nil
			} else if left[r]--; left[r] == 0 {
				data[k] = nil
			}''')
repl('''	ready := make([]bool, len(p.reads))''','''	ready := make([]bool, nslots)''')
repl('''				data[r], errs[r], ready[r] = d, err, true''','''				k := slotOf(int32(r))
				data[k], errs[k], ready[k] = d, err, true''')
repl('''		r := p.seqR[q]
		if r == next {
			pre.at(tbl, p, int(r))
			mu.Lock()
			for !ready[r] {
				cond.Wait()
			}
			consumed = int(r) + 1
			cond.Broadcast()
			mu.Unlock()
			next++
		}
		chans[int(j)%workers] <- job{int32(j), data[r], errs[r]}
		if left[r]--; left[r] == 0 {
			data[r] = nil
		}''','''		r := p.seqR[q]
		k := slotOf(r)
		var item job
		if r == next {
			pre.at(tbl, p, int(r))
			mu.Lock()
			for !ready[k] {
				cond.Wait()
			}
			if once {
				// Copy the result before releasing the claim window. A
				// newer reader can then reuse this slot without racing
				// the hasher, whose job has its own data/error values.
				item = job{int32(j), data[k], errs[k]}
				data[k], errs[k], ready[k] = nil, nil, false
			}
			consumed = int(r) + 1
			cond.Broadcast()
			mu.Unlock()
			next++
		}
		if once {
			chans[int(j)%workers] <- item
			continue
		}
		chans[int(j)%workers] <- job{int32(j), data[k], errs[k]}
		if left[r]--; left[r] == 0 {
			data[k] = nil
		}''')
helper='''// wholeRunReadSlots selects bounded storage only for a strictly ordered
// one-use schedule. Reused reads or small schedules keep the old arrays.
func wholeRunReadSlots(p *wholePlan, workers int) (int, bool) {
	n := len(p.reads)
	if n < 256 || n != len(p.seqR) {
		return n, false
	}
	for i, r := range p.seqR {
		if int(r) != i {
			return n, false
		}
	}
	if workers <= 1 {
		return 1, true
	}
	return min(n, 2*workers), true
}

'''
q.write_text(s[:m.start()]+helper+x+s[m.end():])
t.write_text('package main\nimport("crypto/sha256";"encoding/hex";"fmt";"hash";"slices";"sync")\n'+old.replace('func (s *Store) runWhole(','func ma2552OldRun(s *Store,',1)+'\n')
