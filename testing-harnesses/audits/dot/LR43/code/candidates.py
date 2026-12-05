from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def r(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a)
 s=s.replace(a,b)
mode=sys.argv[3]
if mode not in ('stock','fit','count','adaptive','aware','shared'):
 raise AssertionError(mode)
if mode!='stock':
 r('''			if !c.want(winKey{call.ID, k}) {''','''			key := winKey{call.ID, k}
			// insert cannot retain a window larger than half its shard budget.
			// Serve that exact requested slice without manufacturing a full window.
			canFit := hi-lo <= (c.budget/winShards)/2
			if !canFit {
				c.st.bypass.Add(1)
			}
			if !canFit || !c.want(key) {''')
 r('''// Bypass counts first touches served without decoding a window.''','''// Bypass counts windows served directly without a fill (first touches or no fit).''')
if mode in ('count','adaptive','aware'):
 r('''	ghost       map[winKey]struct{} // keys touched once, not decoded whole (bounded, FIFO)''','''	ghost       map[winKey]uint8 // direct touches up to the admission threshold (bounded, FIFO)''')
 # winCache initialization patterns are intentionally kept local to its declaration.
 a=s.index('func newWinCache(');b=s.index('func (s *Store) SetWindowCache',a)
 frag=s[a:b]
 op='map[winKey]struct{}{}'
 assert frag.count(op)==1
 s=s[:a]+frag.replace(op,'map[winKey]uint8{}')+s[b:]
 r('''func (c *winCache) want(k winKey) bool {
	sh := c.shard(k)''','''func (c *winCache) want(k winKey) bool { return c.wantAfter(k, 2) }

func (c *winCache) wantAfter(k winKey, touches uint8) bool {
	sh := c.shard(k)''')
 r('''	if _, ok := sh.ghost[k]; ok {
		return true
	}
	if len(sh.ghostQ) >= winGhost''','''	if seen, ok := sh.ghost[k]; ok {
		if seen >= touches-1 {
			return true
		}
		sh.ghost[k] = seen + 1
		c.st.bypass.Add(1)
		return false
	}
	if len(sh.ghostQ) >= winGhost''')
 r('''	sh.ghost[k] = struct{}{}
	sh.ghostQ = append(sh.ghostQ, k)''','''	sh.ghost[k] = 1
	sh.ghostQ = append(sh.ghostQ, k)''')
 if mode=='count':
  r('''			if !canFit || !c.want(key) {''','''			if !canFit || !c.wantAfter(key, 4) {''')
 else:
  r('''			if !canFit || !c.want(key) {''','''			// Candidate policy: only tiny executable requests in the
			// first part of a restart are likely to be cheaper than a fill.
			touches := uint8(2)
			if call.Rep.Kind == repKindExe && min(end, hi)-max(off, lo) <= 1024 &&
				max(off, lo)%exeBlock < exeBlock/4 {
				touches = 4
			}
			if !canFit || !c.wantAfter(key, touches) {''')
 if mode=='aware':
  r("""			if !canFit || !c.wantAfter(key, touches) {""","""			// Use authenticated, already-decoded geometry only. Never parse a
			// table just to predict whether a small read can avoid admission.
			if canFit && call.Rep.Kind == repKindZip && min(end, hi)-max(off, lo) <= 1024 &&
				call.env.Cache != nil {
				if z, ok := call.env.Cache.getDerived(call.ID).([]zipSeg); ok {
					i := sort.Search(len(z), func(i int) bool { return z[i].out+z[i].outLen > lo })
					if i < len(z) && z[i].kind == zipSegStored && z[i].out <= lo && hi <= z[i].out+z[i].outLen {
						touches = 6
					}
				}
			}
			if !canFit || !c.wantAfter(key, touches) {""")
if mode=='shared':
 r("""type winEnt struct {""","""type winSliceKey struct {
	window winKey
	off, end int64
}

type winEnt struct {""")
 r("""	flights     map[winKey]*winFlight
	ghost""","""	flights     map[winKey]*winFlight
	slices      map[winSliceKey]*winFlight
	ghost""")
 r("""// insert adds a window to probation""","""// slice shares an exact narrow read only while it is in flight. Exact offset
// and length participate in the key; the full-window flight map is unchanged.
// A shard with 32 already active slices runs additional keys directly.
func (c *winCache) slice(k winSliceKey, fill func() ([]byte, error)) ([]byte, error) {
	sh := c.shard(k.window)
	sh.mu.Lock()
	if f := sh.slices[k]; f != nil {
		sh.mu.Unlock()
		c.st.joins.Add(1)
		<-f.done
		return f.data, f.err
	}
	if len(sh.slices) >= 32 {
		sh.mu.Unlock()
		return fill()
	}
	if sh.slices == nil {
		sh.slices = make(map[winSliceKey]*winFlight)
	}
	f := &winFlight{done: make(chan struct{})}
	sh.slices[k] = f
	sh.mu.Unlock()
	f.data, f.err = fill()
	sh.mu.Lock()
	delete(sh.slices, k)
	sh.mu.Unlock()
	close(f.done)
	return f.data, f.err
}

// insert adds a window to probation""")
 r("""			if !canFit {
				c.st.bypass.Add(1)
			}""","""			if !canFit {
				c.st.bypass.Add(1)
				if n <= 1024 && off >= lo && end <= hi {
					data, err := c.slice(winSliceKey{key, off, end}, func() ([]byte, error) {
						produce, err := repRangeReader(call, off, n)
						if err != nil || produce == nil {
							return nil, cmp.Or(err, fmt.Errorf("%w: no range reader", errRepUnsupported))
						}
						var b bytes.Buffer
						b.Grow(int(n))
						if err := produce(&b); err != nil {
							return nil, err
						}
						if int64(b.Len()) != n {
							return nil, errRepShort
						}
						return b.Bytes(), nil
					})
					if err != nil {
						return err
					}
					_, err = w.Write(data)
					return err
				}
			}""")
Path(sys.argv[2]).write_text(s)
