from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) runWhole(');b=s.index('\n}\n',a)+3
v=s[a:b]
Path(sys.argv[3]).write_text('package main\n\nimport("crypto/sha256";"encoding/hex";"fmt";"hash";"math";"slices";"sync")\n\n'+v.replace('func (s *Store) runWhole(', 'func (s *Store) ma2714StockRunWhole('))
def edit(old,new):
 global v
 assert v.count(old)==1,old
 v=v.replace(old,new)
edit('feed := func(j int, data []byte, err error) {','''type hashWork struct {
		free [8]hash.Hash
		n int
		sum [sha256.Size]byte
	}
	release := func(w *hashWork, st *state) {
		if st.hs != nil && w.n < len(w.free) {
			w.free[w.n] = st.hs
			w.n++
		}
		st.hs = nil
	}
	feed := func(w *hashWork, j int, data []byte, err error) {''')
edit('st.failed, st.hs = true, nil','''st.failed = true
			release(w, st)''')
edit('st.hs = sha256.New()','''if w.n == 0 {
				st.hs = sha256.New()
			} else {
				w.n--
				st.hs = w.free[w.n]
				w.free[w.n] = nil
				st.hs.Reset()
			}''')
edit('[32]byte(st.hs.Sum(nil))','[32]byte(st.hs.Sum(w.sum[:0]))')
edit('''		st.hs = nil
	}
	data''','''		release(w, st)
	}
	data''')
edit('''		next := int32(0)
		for q''','''		var hw hashWork
		next := int32(0)
		for q''')
edit('feed(int(j), data[r], errs[r])','feed(&hw, int(j), data[r], errs[r])')
edit('''			for jb := range c {
				feed(int(jb.j), jb.data, jb.err)''','''			var w hashWork
			for jb := range c {
				feed(&w, int(jb.j), jb.data, jb.err)''')
Path(sys.argv[2]).write_text(s[:a]+v+s[b:])
