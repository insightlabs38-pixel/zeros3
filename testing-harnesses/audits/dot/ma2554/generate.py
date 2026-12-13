from pathlib import Path
import re,sys
p,q,t,official=map(Path,sys.argv[1:])
s=p.read_text();base=official.read_text()
a=s.index('// wholeRunReadSlots selects'); b=s.index('func (s *Store) runWhole(',a)
helper='''// wholeRunReadSlots bounds fresh slots only when a large schedule is
// ordered by first use and repeated reads are sufficiently sparse.
// The old all-indexed path remains the dense-retention fallback.
func wholeRunReadSlots(p *wholePlan, workers int) (int, bool) {
	n := len(p.reads)
	if n < 256 || len(p.uses) != n {
		return n, false
	}
	reused := 0
	for _, uses := range p.uses {
		if uses <= 0 {
			return n, false
		}
		if uses > 1 {
			reused++
		}
	}
	if reused > n/8 {
		return n, false
	}
	first := 0
	for _, r := range p.seqR {
		if int(r) == first {
			first++
		} else if r < 0 || int(r) >= first {
			return n, false
		}
	}
	if first != n {
		return n, false
	}
	if workers <= 1 {
		return 1, true
	}
	return min(n, 2*workers), true
}

'''
s=s[:a]+helper+s[b:]
m=re.search(r'(?m)^func \(s \*Store\) runWhole\(.*?^\}',s,re.S|re.M)
x=m[0].replace('once', 'slotted')
def repl(a,b):
 global x
 assert x.count(a)==1,a[:100]
 x=x.replace(a,b,1)
repl('''	pre := s.newWholePrefetch()
	if workers''','''	// The scheduler owns these few repeated entries. Readers still write
	// only the first-use ring. Entries outlive a ring slot, not their
	// final reference.
	type repeatRead struct {
		data []byte
		err error
		left int32
	}
	var held map[int32]repeatRead
	remember := func(r int32, data []byte, err error) {
		if p.uses[r] > 1 {
			if held == nil {
				held = make(map[int32]repeatRead)
			}
			held[r] = repeatRead{data, err, p.uses[r]-1}
		}
	}
	repeat := func(r int32) ([]byte, error) {
		v, ok := held[r]
		if !ok {
			return nil, errors.New("whole proof schedule has no retained read")
		}
		if v.left--; v.left == 0 {
			delete(held, r)
		} else {
			held[r] = v
		}
		return v.data, v.err
	}
	pre := s.newWholePrefetch()
	if workers''')
repl('''			r := p.seqR[q]
			k := slotOf(r)
			if r == next {''','''			r := p.seqR[q]
			if slotted && r != next {
				d, err := repeat(r)
				feed(int(j), d, err)
				continue
			}
			k := slotOf(r)
			if r == next {''')
repl('''			if slotted {
				data[k], errs[k] = nil, nil''','''			if slotted {
				remember(r, data[k], errs[k])
				data[k], errs[k] = nil, nil''')
repl('''		var item job
		if r == next {''','''		var item job
		fresh := r == next
		if fresh {''')
repl('''		if slotted {
			chans[int(j)%workers] <- item''','''		if slotted {
			if fresh {
				remember(r, item.data, item.err)
			} else {
				d, err := repeat(r)
				item = job{int32(j), d, err}
			}
			chans[int(j)%workers] <- item''')
s=s[:m.start()]+x+s[m.end():]
q.write_text(s)
old=re.search(r'(?m)^func \(s \*Store\) runWhole\(.*?^\}',base,re.S|re.M)[0]
t.write_text('package main\nimport("crypto/sha256";"encoding/hex";"fmt";"hash";"slices";"sync")\n'+old.replace('func (s *Store) runWhole(', 'func ma2554OldRun(s *Store,',1)+'\n')
