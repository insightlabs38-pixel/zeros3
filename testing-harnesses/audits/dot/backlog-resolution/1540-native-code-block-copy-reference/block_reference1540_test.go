package main
import("encoding/binary";"slices")
var census1540 struct{rows,oneTable,oneLiterals,literals,matches,matchBytes,copied,copiedBytes uint64}
func (d *mcDecoder) blockCopy1540(out, b []byte, c mcPar) bool {
	var hd [2]int
	for i := range hd {
		v, w := binary.Uvarint(b)
		if w <= 0 || v > uint64(len(out)) || v >= 1<<21 && i == 1 {
			return false
		}
		hd[i], b = int(v), b[w:]
	}
	nl, ns := hd[0], hd[1]
	if len(b) == 0 || b[0] == 0 || b[0] > mcTables {
		return false
	}
	nt := int(b[0])
	of := d.of[:c.contexts()]
	b, ok := d.sc.arr(of, b[1:])
	if !ok {
		return false
	}
	var at, end [mcTables]int
	sum := 0
	for i := range nt {
		v, w := binary.Uvarint(b)
		if w <= 0 || v > uint64(nl-sum) {
			return false
		}
		b, at[i] = b[w:], sum
		sum += int(v)
		end[i] = sum
	}
	if sum != nl {
		return false
	}
	// A cursor moves at most nl from where it starts, so none leaves twice nl, whatever the contexts say.
	d.lits = slices.Grow(d.lits[:0], 2*nl+1)[:2*nl+1]
	for i := range nt {
		if b, ok = d.sc.arr(d.lits[at[i]:end[i]], b); !ok {
			return false
		}
	}
	for i := range of {
		if int(of[i]) >= nt {
			return false
		}
	}
	d.sc.tok = scGrow(d.sc.tok, ns)
	tok := d.sc.tok[:ns]
	if b, ok = d.sc.arr(tok, b); !ok {
		return false
	}
	lls, mls, b, ok := d.sc.sequences(tok, b, nl, len(out))
	if !ok || len(b) > 0 {
		return false
	}
	op, li, mi, x := 0, 0, 0, (c.shift&c.lanes)<<8
	lits, dist := d.lits, d.sc.dist[:ns]
	for i := 0; ; i++ {
		ll := len(out) - op // the literals behind the last sequence
		var ml, dd int
		if i < ns {
			t := tok[i]
			ll, ml, dd = int(t>>4&3), int(t&15)+2, int(dist[i])
			if ll == 3 {
				ll += int(lls[li])
				li++
			}
			if ml == 17 {
				ml += int(mls[mi])
				mi++
			}
		}
		if c.lanes == 0 {
			q := out[op : op+ll]
			for k := range q {
				t := d.of[x&255] & (mcTables - 1)
				v := lits[at[t]]
				at[t]++
				q[k] = v
				x = int(v)
			}
			op += ll
		} else {
			for q := out[op : op+ll]; len(q) > 0; q = q[1:] {
				t := d.of[x&1023] & (mcTables - 1)
				v := lits[at[t]]
				at[t]++
				q[0] = v
				op++
				x = ((op+c.shift)&3)<<8 | int(v)
			}
		}
		if i >= ns {
			break
		}
		if dd > op || dd <= 0 {
			return false
		}
		if ml >= 32 && dd >= ml {
			copy(out[op:op+ml],out[op-dd:op-dd+ml])
		} else if dd >= 16 && len(out)-op-ml >= scPad {
			for k := 0; k < ml; k += 16 {
				*(*[16]byte)(out[op+k:]) = *(*[16]byte)(out[op-dd+k:])
			}
		} else {
			q, s := out[op:op+ml], out[op-dd:]
			for i := range q {
				q[i] = s[i]
			}
		}
		op += ml
		x = ((op+c.shift)&c.lanes)<<8 | int(out[op-1])
	}
	return at == end
}

func mcDecodeCopy1540(out, b []byte) bool {
	if len(b) == 0 || b[0] > mcX86 {
		return false
	}
	d := mcDecoders.Get().(*mcDecoder)
	defer mcDecoders.Put(d)
	form := b[0]
	b = b[1:]
	if form < mcX86 {
		if len(out) < 4 || !d.blockCopy1540(out, b, mcPar{3, 4 - int(form)}) {
			return false
		}
		mcWords(out, int(form), true)
		return true
	}
	k, w := binary.Uvarint(b)
	if w <= 0 || k > uint64(len(b)) {
		return false
	}
	b = b[w:]
	d.runs = d.runs[:0]
	last := 0
	for range k {
		v, w := binary.Uvarint(b)
		if w <= 0 || v > uint64(len(out)-last) {
			return false
		}
		last += int(v)
		d.runs, b = append(d.runs, last), b[w:]
	}
	if last != len(out) {
		return false
	}
	var n [mcCols]int
	sum := 0
	for i := range n {
		v, w := binary.Uvarint(b)
		if w <= 0 || v > uint64(len(out)-sum) || i >= mcWide && i <= mcImm32 && v&3 != 0 {
			return false
		}
		n[i], b = int(v), b[w:]
		sum += int(v)
	}
	if sum != len(out) { // every byte is in one column
		return false
	}
	ok := true
	d.val = append(d.val[:0], 0) // of kind 0
	var at, end [16]uint32
	for i, k := range n {
		if i == mcOps {
			continue
		}
		a := slices.Grow(d.col[i][:0], k+scPad)[:k]
		d.col[i] = a
		wide, planes := i >= mcWide && i <= mcImm32, false
		if wide {
			if len(b) == 0 || b[0] > 1 {
				return false
			}
			planes, b = b[0] == 1, b[1:]
		}
		q := k / 4
		if planes {
			for j := range 4 {
				if b, ok = d.column(a[j*q:(j+1)*q], b); !ok {
					return false
				}
			}
		} else if b, ok = d.column(a, b); !ok {
			return false
		}
		if i == mcRest {
			break
		}
		if !wide {
			q = k
		}
		at[i] = uint32(len(d.val))
		d.val = slices.Grow(d.val, q)[:len(d.val)+q]
		end[i] = uint32(len(d.val))
		v := d.val[at[i]:]
		switch {
		case planes:
			a0, a1, a2, a3 := a[:q], a[q:2*q], a[2*q:3*q], a[3*q:]
			for j := range v {
				v[j] = uint32(a0[j])<<24 | uint32(a1[j])<<16 | uint32(a2[j])<<8 | uint32(a3[j])
			}
		case wide:
			for j := range v {
				v[j] = binary.BigEndian.Uint32(a[4*j:])
			}
		default:
			for j := range v {
				v[j] = uint32(a[j])
			}
		}
		if i == mcJump {
			for j, x := range v {
				v[j] = x>>1 ^ -(x & 1)
			}
		}
	}
	m := n[mcOps]
	d.col[mcOps] = slices.Grow(d.col[mcOps][:0], m+mcMargin)[:m+mcMargin]
	clear(d.col[mcOps][m:])
	return d.blockCopy1540(d.col[mcOps][:m], b, mcPar{}) && d.join(out, d.runs, at, end)
}

func (d *mcDecoder) blockCensus1540(out, b []byte, c mcPar) bool {
	var hd [2]int
	for i := range hd {
		v, w := binary.Uvarint(b)
		if w <= 0 || v > uint64(len(out)) || v >= 1<<21 && i == 1 {
			return false
		}
		hd[i], b = int(v), b[w:]
	}
	nl, ns := hd[0], hd[1]
	if len(b) == 0 || b[0] == 0 || b[0] > mcTables {
		return false
	}
	nt := int(b[0])
	census1540.rows++;if nt==1 {census1540.oneTable++;census1540.oneLiterals+=uint64(nl)};census1540.literals+=uint64(nl)
	of := d.of[:c.contexts()]
	b, ok := d.sc.arr(of, b[1:])
	if !ok {
		return false
	}
	var at, end [mcTables]int
	sum := 0
	for i := range nt {
		v, w := binary.Uvarint(b)
		if w <= 0 || v > uint64(nl-sum) {
			return false
		}
		b, at[i] = b[w:], sum
		sum += int(v)
		end[i] = sum
	}
	if sum != nl {
		return false
	}
	// A cursor moves at most nl from where it starts, so none leaves twice nl, whatever the contexts say.
	d.lits = slices.Grow(d.lits[:0], 2*nl+1)[:2*nl+1]
	for i := range nt {
		if b, ok = d.sc.arr(d.lits[at[i]:end[i]], b); !ok {
			return false
		}
	}
	for i := range of {
		if int(of[i]) >= nt {
			return false
		}
	}
	d.sc.tok = scGrow(d.sc.tok, ns)
	tok := d.sc.tok[:ns]
	if b, ok = d.sc.arr(tok, b); !ok {
		return false
	}
	lls, mls, b, ok := d.sc.sequences(tok, b, nl, len(out))
	if !ok || len(b) > 0 {
		return false
	}
	op, li, mi, x := 0, 0, 0, (c.shift&c.lanes)<<8
	lits, dist := d.lits, d.sc.dist[:ns]
	for i := 0; ; i++ {
		ll := len(out) - op // the literals behind the last sequence
		var ml, dd int
		if i < ns {
			t := tok[i]
			ll, ml, dd = int(t>>4&3), int(t&15)+2, int(dist[i])
			if ll == 3 {
				ll += int(lls[li])
				li++
			}
			if ml == 17 {
				ml += int(mls[mi])
				mi++
			}
		}
		if c.lanes == 0 {
			q := out[op : op+ll]
			for k := range q {
				t := d.of[x&255] & (mcTables - 1)
				v := lits[at[t]]
				at[t]++
				q[k] = v
				x = int(v)
			}
			op += ll
		} else {
			for q := out[op : op+ll]; len(q) > 0; q = q[1:] {
				t := d.of[x&1023] & (mcTables - 1)
				v := lits[at[t]]
				at[t]++
				q[0] = v
				op++
				x = ((op+c.shift)&3)<<8 | int(v)
			}
		}
		if i >= ns {
			break
		}
		if dd > op || dd <= 0 {
			return false
		}
		census1540.matches++;census1540.matchBytes+=uint64(ml);if ml>=32&&dd>=ml{census1540.copied++;census1540.copiedBytes+=uint64(ml)}
		if dd >= 16 && len(out)-op-ml >= scPad {
			for k := 0; k < ml; k += 16 {
				*(*[16]byte)(out[op+k:]) = *(*[16]byte)(out[op-dd+k:])
			}
		} else {
			q, s := out[op:op+ml], out[op-dd:]
			for i := range q {
				q[i] = s[i]
			}
		}
		op += ml
		x = ((op+c.shift)&c.lanes)<<8 | int(out[op-1])
	}
	return at == end
}

func mcDecodeCensus1540(out, b []byte) bool {
	if len(b) == 0 || b[0] > mcX86 {
		return false
	}
	d := mcDecoders.Get().(*mcDecoder)
	defer mcDecoders.Put(d)
	form := b[0]
	b = b[1:]
	if form < mcX86 {
		if len(out) < 4 || !d.blockCensus1540(out, b, mcPar{3, 4 - int(form)}) {
			return false
		}
		mcWords(out, int(form), true)
		return true
	}
	k, w := binary.Uvarint(b)
	if w <= 0 || k > uint64(len(b)) {
		return false
	}
	b = b[w:]
	d.runs = d.runs[:0]
	last := 0
	for range k {
		v, w := binary.Uvarint(b)
		if w <= 0 || v > uint64(len(out)-last) {
			return false
		}
		last += int(v)
		d.runs, b = append(d.runs, last), b[w:]
	}
	if last != len(out) {
		return false
	}
	var n [mcCols]int
	sum := 0
	for i := range n {
		v, w := binary.Uvarint(b)
		if w <= 0 || v > uint64(len(out)-sum) || i >= mcWide && i <= mcImm32 && v&3 != 0 {
			return false
		}
		n[i], b = int(v), b[w:]
		sum += int(v)
	}
	if sum != len(out) { // every byte is in one column
		return false
	}
	ok := true
	d.val = append(d.val[:0], 0) // of kind 0
	var at, end [16]uint32
	for i, k := range n {
		if i == mcOps {
			continue
		}
		a := slices.Grow(d.col[i][:0], k+scPad)[:k]
		d.col[i] = a
		wide, planes := i >= mcWide && i <= mcImm32, false
		if wide {
			if len(b) == 0 || b[0] > 1 {
				return false
			}
			planes, b = b[0] == 1, b[1:]
		}
		q := k / 4
		if planes {
			for j := range 4 {
				if b, ok = d.column(a[j*q:(j+1)*q], b); !ok {
					return false
				}
			}
		} else if b, ok = d.column(a, b); !ok {
			return false
		}
		if i == mcRest {
			break
		}
		if !wide {
			q = k
		}
		at[i] = uint32(len(d.val))
		d.val = slices.Grow(d.val, q)[:len(d.val)+q]
		end[i] = uint32(len(d.val))
		v := d.val[at[i]:]
		switch {
		case planes:
			a0, a1, a2, a3 := a[:q], a[q:2*q], a[2*q:3*q], a[3*q:]
			for j := range v {
				v[j] = uint32(a0[j])<<24 | uint32(a1[j])<<16 | uint32(a2[j])<<8 | uint32(a3[j])
			}
		case wide:
			for j := range v {
				v[j] = binary.BigEndian.Uint32(a[4*j:])
			}
		default:
			for j := range v {
				v[j] = uint32(a[j])
			}
		}
		if i == mcJump {
			for j, x := range v {
				v[j] = x>>1 ^ -(x & 1)
			}
		}
	}
	m := n[mcOps]
	d.col[mcOps] = slices.Grow(d.col[mcOps][:0], m+mcMargin)[:m+mcMargin]
	clear(d.col[mcOps][m:])
	return d.blockCensus1540(d.col[mcOps][:m], b, mcPar{}) && d.join(out, d.runs, at, end)
}

