package main
import("encoding/binary";"slices";"bytes";"testing";"math/rand/v2")
func (d *mcDecoder) blockStock1543(out, b []byte, c mcPar) bool {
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


func compareBlock1543(t *testing.T,p []byte,c mcPar){
 e:=mcEncoders.Get().(*mcEncoder);z:=e.block(nil,p,c);mcEncoders.Put(e)
 a,b:=make([]byte,len(p)),make([]byte,len(p))
 var d1,d2 mcDecoder
 if !d1.blockStock1543(a,z,c)||!d2.block(b,z,c)||!bytes.Equal(a,p)||!bytes.Equal(a,b){t.Fatal("exact block roundtrip")}
}
func TestBacklogPackBlock1543(t *testing.T){
 r:=rand.New(rand.NewPCG(1543,195))
 for n:=0;n<72;n++{p:=make([]byte,128+r.IntN(16384));for i:=range p{p[i]=byte(r.Uint64());if i>=64&&n%3!=0&&i%256<180{p[i]=p[i-64]}}
  compareBlock1543(t,p,mcPar{});compareBlock1543(t,p,mcPar{3,n&3})
 }
}
func FuzzBacklogPackBlock1543(f *testing.F){
 f.Add(bytes.Repeat([]byte("storage-reference-match-coverage"),64),uint8(0))
 f.Add(bytes.Repeat([]byte{1,2,3,4,5,6,7,8},128),uint8(3))
 f.Fuzz(func(t *testing.T,p []byte,v uint8){if len(p)<128||len(p)>8192{return};c:=mcPar{};if v&1!=0{c=mcPar{3,int(v>>1&3)}};compareBlock1543(t,p,c)})
}
