from pathlib import Path
import sys

p=Path("zeros3.go")
s=p.read_text()
def edit(old,new):
    global s
    assert s.count(old)==1, old
    s=s.replace(old,new)

if sys.argv[1]=='repeat':
    edit('''		if dist >= int(n) {
			copy(win[pos:pos+int(n)], win[pos-dist:])
		} else {
			for i := range int(n) {
				win[pos+i] = win[pos-dist+i]
			}
		}
		pos += int(n)''','''		if dist >= int(n) {
			copy(win[pos:pos+int(n)], win[pos-dist:])
		} else if n >= 32 && dist == 1 {
			dst := win[pos : pos+int(n)]
			word := uint64(win[pos-1]) * 0x0101010101010101
			for len(dst) >= 8 {
				binary.LittleEndian.PutUint64(dst, word)
				dst = dst[8:]
			}
			for i := range dst {
				dst[i] = byte(word)
			}
		} else if n >= 32 && dist > 0 && dist <= int(n)/2 {
			dst := win[pos : pos+int(n)]
			written := copy(dst, win[pos-dist:pos])
			for written < len(dst) {
				written += copy(dst[written:], dst[:written])
			}
		} else {
			for i := range int(n) {
				win[pos+i] = win[pos-dist+i]
			}
		}
		pos += int(n)''')
elif sys.argv[1]=='prices':
    edit('''	for ls := range lzrcLenStates {
		for slot := uint32(0); slot < 64; slot++ {
			s := rcTreePrice(e.p.slot[ls][:], 6, slot)
			if slot >= lzrcEndPosModel {
				s += (slot>>1 - 1 - lzrcAlignBits) << 4
			}''','''	var slotNodes [128]uint32
	for ls := range lzrcLenStates {
		for slot, s := range rcTreePrices(slotNodes[:], e.p.slot[ls][:], 6) {
			if slot >= lzrcEndPosModel {
				s += uint32(slot>>1 - 1 - lzrcAlignBits) << 4
			}''')
elif sys.argv[1]=='horizon':
    edit('''			for l := n; l >= lzrcMinMatch; l-- {
				if k+l > horizon {
					continue
				}
				p := base + e.repLenPrices[ps][l]''','''			for l := min(n, horizon-k); l >= lzrcMinMatch; l-- {
				p := base + e.repLenPrices[ps][l]''')
    edit('''		for _, m := range ms {
			var dp [lzrcLenStates]uint32''','''		for _, m := range ms {
			hi := min(int(m.len), horizon-k)
			if hi < lo {
				// Still participate in the length decision below; only
				// price work for unreachable transitions is skipped.
				longest = max(longest, int(m.len))
				continue
			}
			var dp [lzrcLenStates]uint32''')
    edit('''			hi := min(int(m.len), horizon-k)
			for l := lo; l <= hi; l++ {''',
         '''			for l := lo; l <= hi; l++ {''')
elif sys.argv[1]=='matches':
    edit('''	// A short match far away costs more than its literals.
	for len(ms) > 0 && ms[0].len == 2 && ms[0].dist > 128 {
		ms = ms[1:]
	}
	e.matches = ms''','''	// Keep the scratch base. Returning a trimmed view must not advance
	// the base that the next match search reuses.
	e.matches = ms
	// A short match far away costs more than its literals.
	for len(ms) > 0 && ms[0].len == 2 && ms[0].dist > 128 {
		ms = ms[1:]
	}''')
elif sys.argv[1]=='fd':
    edit('''		d.refs++
		c.unlink(d)
		c.front(d)
		c.mu.Unlock()
		return d, nil''','''		d.refs++
		if c.lru.next != d {
			c.unlink(d)
			c.front(d)
		}
		c.mu.Unlock()
		return d, nil''')
    edit('''		o.refs++
		c.unlink(o)
		c.front(o)
		return o, nil''','''		o.refs++
		if c.lru.next != o {
			c.unlink(o)
			c.front(o)
		}
		return o, nil''')
else:
    raise SystemExit('unknown variant')
p.write_text(s)
