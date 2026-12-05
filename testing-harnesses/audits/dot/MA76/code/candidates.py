#!/usr/bin/env python3
"""Derive independently applicable MA76 variants from the pinned DF39 file."""
from pathlib import Path
import sys
s = Path(sys.argv[1]).read_text()
def replace(old, new):
    global s
    if s.count(old) != 1:
        raise RuntimeError((s.count(old), old))
    s = s.replace(old, new, 1)

def edge():
    replace("""	const ch = 64
	if n <= int64(want) {""", """	const ch = 64
	if n <= 0 || want <= 0 {
		return nil
	}
	if n <= int64(want) {""")
    replace("""	k := int64(want / ch)
	out := make([][2]int64, 0, k)""", """	k := int64(want / ch)
	if k < 2 {
		take := int64(min(ch, want))
		lo := (n - take) / 2
		return [][2]int64{{lo, lo + take}}
	}
	out := make([][2]int64, 0, k)""")

def proxy():
    # Histogram iteration and math.Log2 summation deliberately do not change.
    replace("""func (e *ncNumcore_encoder) readTarget(""", """// Score ordered key residuals without materializing the residual or exponent slices.
func ncNumcore_keyProxy(d ncNumcoreDType, target, pred []byte) float64 {
	w := d.Width()
	sh, mask := ncNumcore_expShiftMask(d)
	n := len(target) / w
	emax := 0
	for i := 0; i < n; i++ {
		emax = max(emax, int(ncNumcoreLE(pred, w, i)>>sh)&mask)
	}
	eb := max(0, emax-63)
	var cnt [ncNumcoreNRCSyms]int
	raw := 0
	switch w {
	case 4:
		for i := 0; i < 4*n; i += 4 {
			t, p := binary.LittleEndian.Uint32(target[i:]), binary.LittleEndian.Uint32(pred[i:])
			l := bits.Len32(ncNumcore_zigzag4(ncNumcore_key4(t)-ncNumcore_key4(p)))
			e := max(0, int(p>>sh)&mask-eb)
			cnt[l+e]++
			raw += max(0,l-1)
		}
	case 2:
		for i := 0; i < 2*n; i += 2 {
			t, p := binary.LittleEndian.Uint16(target[i:]), binary.LittleEndian.Uint16(pred[i:])
			l := bits.Len16(ncNumcore_zigzag2(ncNumcore_key2(t)-ncNumcore_key2(p)))
			e := max(0, int(uint32(p)>>sh)&mask-eb)
			cnt[l+e]++
			raw += max(0,l-1)
		}
	default:
		return ncNumcore_nrcProxy(d, ncNumcoreMakeResidual(ncNumcoreRKey,w,target,pred),pred)
	}
	h := 0.0
	for _, c := range cnt {
		if c > 0 {
			h -= float64(c) * math.Log2(float64(c)/float64(n))
		}
	}
	return (h + float64(raw)) / 8
}

func (e *ncNumcore_encoder) readTarget(""")
    replace("ncNumcore_nrcProxy(t.DT, ncNumcoreMakeResidual(ncNumcoreRKey, int(w), tw, pred), pred)", "ncNumcore_keyProxy(t.DT, tw, pred)")
    replace("ncNumcore_nrcProxy(t.DT, ncNumcoreMakeResidual(ncNumcoreRKey, w, tw, pred), pred)", "ncNumcore_keyProxy(t.DT, tw, pred)")

def samples():
    replace("""func ncNumcore_readRef(ctx context.Context, src ncNumcoreSource, ref *ncNumcoreRef, lo int64, n int, tdt ncNumcoreDType, quant bool) (ncNumcoreBase, error) {
	dt, size, cols, ok := src.Info(int(ref.TIdx))""", """func ncNumcore_readRef(ctx context.Context, src ncNumcoreSource, ref *ncNumcoreRef, lo int64, n int, tdt ncNumcoreDType, quant bool) (ncNumcoreBase, error) {
	return ncNumcore_readRefInto(ctx,src,ref,lo,n,tdt,quant,nil)
}

func ncNumcore_readRefInto(ctx context.Context, src ncNumcoreSource, ref *ncNumcoreRef, lo int64, n int, tdt ncNumcoreDType, quant bool, buf []byte) (ncNumcoreBase, error) {
	dt, size, cols, ok := src.Info(int(ref.TIdx))""")
    replace("""	buf := make([]byte, int64(n)*w)
	if ref.Perm.Kind == 0 {""", """	if need := int64(n)*w; need > int64(cap(buf)) {
		buf = make([]byte,need)
	} else {
		buf = buf[:need]
	}
	if ref.Perm.Kind == 0 {""")
    replace("""		var tw []byte
		for _, sp := range spans {
			b, err := e.readTarget(t, sp[0], int(sp[1]-sp[0]))
			if err != nil {
				return 0, err
			}
			tw = append(tw, b...)
		}
		direct := ncNumcore_fpeProxy(t.DT, tw)
		for i := range list {
			var pred []byte
			for _, sp := range spans {
				b, err := ncNumcore_readRef(e.ctx, list[i].src, &ncNumcoreRef{Slot: uint8(list[i].c.Slot), TIdx: uint32(list[i].c.TIdx), Perm: list[i].c.Perm}, sp[0], int(sp[1]-sp[0]), t.DT, false)
				if err != nil {
					return 0, err
				}
				p, err := ncNumcore_predWindow(nil, t.DT, b, sp[0], int(sp[1]-sp[0]), t.Cols)
				if err != nil {
					return 0, err
				}
				pred = append(pred, p...)
			}""", """		var total int64
		for _,sp := range spans {
			total += (sp[1]-sp[0])*w
		}
		tw := make([]byte,total)
		var pos int64
		for _,sp := range spans {
			k := (sp[1]-sp[0])*w
			if err := ncNumcore_readFull(e.tgt,tw[pos:pos+k], t.Off+sp[0]*w); err != nil {
				return 0, err
			}
			pos += k
		}
		direct := ncNumcore_fpeProxy(t.DT, tw)
		pred := make([]byte,total)
		var scratch []byte
		for i := range list {
			pos = 0
			c := list[i].c
			ref := ncNumcoreRef{Slot:uint8(c.Slot), TIdx:uint32(c.TIdx), Perm:c.Perm}
			for _, sp := range spans {
				n := int(sp[1]-sp[0])
				k := int64(n)*w
				out := pred[pos:pos+k:pos+k]
				buf := scratch
				if list[i].dt == t.DT {
					buf = out
				}
				b, err := ncNumcore_readRefInto(e.ctx,list[i].src,&ref,sp[0],n,t.DT,false,buf)
				if err != nil {
					return 0, err
				}
				if list[i].dt != t.DT {
					scratch = b.Data
					for j := range n {
						ncNumcorePutLE(out,int(w),j,ncNumcore_idPred(t.DT,b,j))
					}
				}
				pos += k
			}""")

def qconvert():
    replace("""	var b ncNumcoreBase
	bci := -1
	for k, v := range vs {""", """	var b ncNumcoreBase
	var input [2][]float32 // actual producer arithmetic treats each as read-only
	bci := -1
	for k, v := range vs {""")
    replace("""			bci = v.ci
		}
		if ncQcoreQuantize(got, q, ncNumcore_floatsOf(b, v.q.ViaF16), int(cols), v.qw, ncQcoreArith(v.q.Arith)) != nil {""", """			bci = v.ci
			input = [2][]float32{}
		}
		mode := 0
		if v.q.ViaF16 && b.DT != ncNumcoreDF16 {
			mode = 1
		}
		if input[mode] == nil {
			input[mode] = ncNumcore_floatsOf(b, mode != 0)
		}
		if ncQcoreQuantize(got, q, input[mode], int(cols), v.qw, ncQcoreArith(v.q.Arith)) != nil {""")

def dryrepack():
    replace("""	nw, _ := ncNumcore_numWindows(t.Len, td.Win, td.unit())
	total := 0.0
	pl := &ncNumcore_tplan{ref: ref, src: src, win: td.Win}
	for k := int64(0); k < nw; k++ {
		_, n := td.winBytes(k)
		buf := make([]byte, n)""", """	nw, _ := ncNumcore_numWindows(t.Len, td.Win, td.unit())
	total := 0.0
	pl := &ncNumcore_tplan{ref: ref, src: src, win: td.Win}
	var scratch []byte
	for k := int64(0); k < nw; k++ {
		_, n := td.winBytes(k)
		if n > int64(cap(scratch)) {
			scratch = make([]byte,n)
		}
		buf := scratch[:n]""")

def dryhash():
    replace("""	wd := ncNumcoreWDir{Sum: ncNumcore_sum16(tw)}
	var payload []byte
	storeRaw := func() {""", """	var wd ncNumcoreWDir
	if !dry {
		wd.Sum = ncNumcore_sum16(tw)
	}
	var payload []byte
	storeRaw := func() {""")

def windowmajor():
    replace("""		direct, err = e.fullCost(t, nil, nil)
		if err != nil {
			return nil, err
		}
		for i := range ok {
			r := &ncNumcoreRef{Slot: uint8(ok[i].c.Slot), TIdx: uint32(ok[i].c.TIdx), Perm: ok[i].c.Perm}
			if ok[i].cost, err = e.fullCost(t, r, ok[i].src); err != nil {
				return nil, err
			}
		}""", """		lanes := make([]ncNumcore_fullLane,len(ok)+1)
		lanes[0] = e.fullLane(t, nil, nil)
		for i := range ok {
			r := &ncNumcoreRef{Slot: uint8(ok[i].c.Slot), TIdx: uint32(ok[i].c.TIdx), Perm: ok[i].c.Perm}
			lanes[i+1] = e.fullLane(t,r,ok[i].src)
		}
		if err = e.fullCosts(lanes); err != nil {
			return nil,err
		}
		direct = lanes[0].cost
		for i := range ok {
			ok[i].cost = lanes[i+1].cost
		}""")
    replace("""// planStructured loads one bounded tensor pair""", """// Each exact lane accumulates lengths in the original window order. Target
// bytes are shared across all lanes with identical window geometry; base
// readers, payload choices and scores remain independent.
type ncNumcore_fullLane struct {
	td ncNumcoreTDir
	pl ncNumcore_tplan
	cost float64
}
func (e *ncNumcore_encoder) fullLane(t *ncNumcoreTensor, ref *ncNumcoreRef, src ncNumcoreSource) ncNumcore_fullLane {
	w := e.o.Window
	if ref != nil && ref.Perm.Kind != 0 {
		w=(w+t.Cols-1)/t.Cols*t.Cols
	}
	return ncNumcore_fullLane{td:ncNumcoreTDir{DT:t.DT,Off:t.Off,Len:t.Len,Cols:t.Cols,Win:w,Ref:ref},
		pl:ncNumcore_tplan{ref:ref,src:src,win:w}}
}
func (e *ncNumcore_encoder) fullCosts(lanes []ncNumcore_fullLane) error {
	var scratch []byte
	// Float oracle has at most two geometries (ordinary and row-aligned).
	for i := range lanes {
		t := &lanes[i].td
		seen := false
		for j:=0; j<i; j++ {
			if lanes[j].td.Win==t.Win { seen=true;break }
		}
		if seen {continue}
		nw,_:=ncNumcore_numWindows(t.Len,t.Win,t.unit())
		var group []int
		for j:=i;j<len(lanes);j++ {
			if lanes[j].td.Win==t.Win {group=append(group,j)}
		}
		for k:=int64(0);k<nw;k++ {
			_, n := t.winBytes(k)
			if int64(cap(scratch))<n {scratch=make([]byte,n)}
			b:=scratch[:n]
			if err:=ncNumcore_readFull(e.tgt,b,t.Off+k*t.Win*int64(t.unit()));err!=nil {return err}
			for _,j:=range group {
				l:=&lanes[j]
				_,payload,err:=e.codeWindow(&l.td,&l.pl,k,b,true)
				if err!=nil {return err}
				l.cost+=float64(len(payload))
			}
		}
		e.st.FullEvals+=int64(len(group))
	}
	return nil
}

// planStructured loads one bounded tensor pair""")

def leaders():
    replace("""func (e *ncNumcore_encoder) quantEval(t *ncNumcoreTensor, vs []ncNumcore_qvariant, srows int64) (ex []int64, sb int64, err error) {
	q, el, by, _, cols, _, _ := ncNumcore_qgeom(t)""", """func (e *ncNumcore_encoder) quantEval(t *ncNumcoreTensor, vs []ncNumcore_qvariant, srows int64) ([]int64,int64,error) {
	return e.quantCounts(t,vs,srows,false)
}

// Keep exact scores for all possible leaders. Scope stopping to independent
// simple producers; the full-profile prior still needs every exact score.
func (e *ncNumcore_encoder) quantCounts(t *ncNumcoreTensor, vs []ncNumcore_qvariant, srows int64, prune bool) (ex []int64, sb int64, err error) {
	q, el, by, _, cols, _, _ := ncNumcore_qgeom(t)
	straight := q==ncQcoreQ4_0 || q==ncQcoreQ5_0 || q==ncQcoreQ4_1 || q==ncQcoreQ5_1 || q==ncQcoreQ8_0
	prune=prune && straight && len(vs)>=8 && srows>=8
	step:=srows
	if prune {step=4}
	perRow:=cols/int64(el)
	best:=int64(-1)""")
    replace("""	ex = make([]int64, len(vs))
	got := make([]byte, len(want))
	var b ncNumcoreBase""", """	ex = make([]int64, len(vs))
	got := make([]byte,step*perRow*int64(by))
	var b ncNumcoreBase""")
    replace("""		if ncQcoreQuantize(got, q, input[mode], int(cols), v.qw, ncQcoreArith(v.q.Arith)) != nil {
			ex[k] = -1
			continue
		}
		for i := int64(0); i < sb; i++ {
			if bytes.Equal(got[i*int64(by):(i+1)*int64(by)], want[i*int64(by):(i+1)*int64(by)]) {
				ex[k]++
			}
		}""", """		var invalid bool
		for lo:=int64(0);lo<srows;lo+=step {
			hi:=min(lo+step,srows)
			count:=(hi-lo)*perRow
			encoded:=got[:count*int64(by)]
			if ncQcoreQuantize(encoded,q,input[mode][lo*cols:hi*cols],int(cols),v.qw,ncQcoreArith(v.q.Arith))!=nil {
				ex[k] = -1
				invalid=true
				break
			}
			start:=lo*perRow
			for i:=int64(0);i<count;i++ {
				if bytes.Equal(encoded[i*int64(by):(i+1)*int64(by)],want[(start+i)*int64(by):(start+i+1)*int64(by)]) {ex[k]++}
			}
			if prune && ex[k]+sb-hi*perRow < best {
				ex[k]=-1 // Fewer exact blocks even if every remaining one matches.
				break
			}
		}
		if invalid {continue}
		best=max(best,ex[k])""")
    replace("ex, nb, err := e.quantEval(t, vs, srows)", "ex, nb, err := e.quantCounts(t, vs, srows, true)")

def leadersguard():
    replace("""	step:=srows
	if prune {step=4}
	perRow:=cols/int64(el)""", """	perRow:=cols/int64(el)""")
    replace("got := make([]byte,step*perRow*int64(by))", "got := make([]byte,len(want))")
    replace("""		var invalid bool
		for lo:=int64(0);lo<srows;lo+=step {""", """		step := srows
		// Until an incumbent is strong, the bound cannot save many rows.
		// Keep the native single producer call on rejected or ambiguous inputs.
		if prune && best >= (sb+1)/2 { step=4 }
		var invalid bool
		for lo:=int64(0);lo<srows;lo+=step {""")
    replace("if prune && ex[k]+sb-hi*perRow < best {", "if step<srows && ex[k]+sb-hi*perRow < best {")

def writerpool():
    replace("""	jobs := make(chan *job, o.Workers)
	done := make(chan *job, 2*o.Workers)
	ctx2, cancel := context.WithCancel(ctx)""", """	jobs := make(chan *job, o.Workers)
	done := make(chan *job, 2*o.Workers)
	// Returned only after the ordered writer consumes the payload, which
	// can alias the input window in the native raw and direct lanes.
	free := make(chan *job, 2*o.Workers+2)
	ctx2, cancel := context.WithCancel(ctx)""")
    replace("""				j.buf = nil
				j.wg.Done()""", """				j.wg.Done()""")
    replace("""				buf := make([]byte, n)
				if err := ncNumcore_readFull(target, buf, t.Off+off); err != nil {
					dispErr = err
					cancel()
					return
				}
				h.Write(buf)
				j := &job{td: td, pl: pl, k: k, buf: buf}
				j.wg.Add(1)""", """				var j *job
				select {
				case j = <-free:
				default:
					j = &job{}
				}
				if cap(j.buf)<int(n) || cap(j.buf)>2*int(n) {
					j.buf = make([]byte,n)
				} else {
					j.buf = j.buf[:n]
				}
				if err := ncNumcore_readFull(target, j.buf, t.Off+off); err != nil {
					dispErr = err
					cancel()
					return
				}
				h.Write(j.buf)
				j.td,j.pl,j.k=td,pl,k
				j.wg.Add(1)""")
    replace("""		j.wg.Wait()
		if first != nil {
			continue
		}
		if first = j.err; first == nil {
			j.td.W[j.k] = j.wd
			_, first = cw.Write(j.pay)
			st.Windows++
			st.ModeBytes[j.wd.Mode] += j.wd.PLen
			st.ModeCount[j.wd.Mode]++
			if j.wd.Narrow != 0 {
				st.Narrowed++
			}
		}
		if first != nil {
			cancel()
		}""", """		j.wg.Wait()
		if first == nil {
			if first = j.err; first == nil {
				j.td.W[j.k] = j.wd
				_, first = cw.Write(j.pay)
				st.Windows++
				st.ModeBytes[j.wd.Mode] += j.wd.PLen
				st.ModeCount[j.wd.Mode]++
				if j.wd.Narrow != 0 {
					st.Narrowed++
				}
			}
			if first != nil {
				cancel()
			}
		}
		j.td,j.pl,j.pay,j.err=nil,nil,nil,nil
		select {
		case free <- j:
		default:
		}""")

for name in sys.argv[3].split(","):
    globals()[name]()
Path(sys.argv[2]).write_text(s)
