#!/usr/bin/env python3
"""Build exact MA77 scratch candidates from their pinned engine."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def replace(a,b):
    global s
    if s.count(a)!=1:
        raise RuntimeError((s.count(a),a))
    s=s.replace(a,b,1)

def sharedelta():
    replace("""	w := tdt.Width()
	n := len(target) / w
	cols := int(shape[len(shape)-1])
	rows := n / cols
	D := make([]float32, n)
	for i := 0; i < n; i++ {""", """	cols := int(shape[len(shape)-1])
	return ncNumcore_lowRankDelta(ncNumcore_fitDelta(tdt,base,target), cols, r, prec, iters, seed)
}

// Build once when the structured planner tries several independent ranks.
func ncNumcore_fitDelta(tdt ncNumcoreDType, base ncNumcoreBase, target []byte) []float32 {
	w:=tdt.Width()
	n:=len(target)/w
	D:=make([]float32,n)
	for i := 0; i < n; i++ {""")
    replace("""		D[i] = float32(d)
	}
	if r > rows {""", """		D[i] = float32(d)
	}
	return D
}

func ncNumcore_lowRankDelta(D []float32, cols, r int, prec uint8, iters int, seed int64) *ncNumcoreParams {
	rows:=len(D)/cols
	if r > rows {""")
    replace("""	if lowOK {
		for _, r := range []int{1, 2, 4, 8, 16} {
			if r >= rows || r >= cols {
				break
			}
			try(ncNumcoreLowRankFit(t.DT, shape, r, 4, b, tw, 2, 1))
		}
	}""", """	if lowOK {
		delta:=ncNumcore_fitDelta(t.DT,b,tw)
		for _, r := range []int{1, 2, 4, 8, 16} {
			if r >= rows || r >= cols {
				break
			}
			try(ncNumcore_lowRankDelta(delta,cols,r,4,2,1))
		}
	}""")

def svdwork():
    replace("""	W := make([]float64, cols*k)
	for it := 0; it < iters; it++ {""", """	// Omega is dead. The power and final transpose products clear their destination.
	W := om
	for it := 0; it < iters; it++ {""")
    replace("""	Z := make([]float64, cols*k)
	mulDT(Q, k, Z)""","""	Z := W
	mulDT(Q, k, Z)""")

def affine():
    replace("""// FitAffineRobust chooses per group among identity, least-squares, scale-only and offset-only""", """type ncNumcore_affChoice struct{ a, c float32 }

// Share sample unpacking but preserve each candidate's native expression,
// finite fallback and first-on-tie ordering.
func ncNumcore_affCosts(d ncNumcoreDType, base ncNumcoreBase, target []byte, lo,hi,stride int, cands [4]ncNumcore_affChoice) (scores [4]int) {
	w:=d.Width()
	mask:=ncNumcoreMask(w)
	var same [4]int
	for j,c:=range cands {
		same[j]=j
		for k:=0;k<j;k++ {
			p:=cands[k]
			if math.Float32bits(c.a)==math.Float32bits(p.a) && math.Float32bits(c.c)==math.Float32bits(p.c) {
				same[j]=k
				break
			}
		}
	}
	for i:=lo;i<hi;i+=stride {
		b:=base.at(i)
		tk:=ncNumcoreKey(ncNumcoreLE(target,w,i),w)
		finite:=ncNumcoreFinite(b)
		var fallback uint32
		var have bool
		for j,c:=range cands {
			if same[j]!=j {continue}
			var pv uint32
			ok:=false
			if finite {
				y:=float64(float64(c.a)*b)+float64(c.c)
				if ncNumcoreFinite(y) {
					pv=ncNumcoreFromF64(d,y)
					ok=true
				}
			}
			if !ok {
				if !have {
					fallback=ncNumcore_idPred(d,base,i)
					have=true
				}
				pv=fallback
			}
			scores[j]+=ncNumcoreBitlen(ncNumcoreZigzag((tk-ncNumcoreKey(pv,w))&mask,w))
		}
	}
	for j,k:=range same {
		if j!=k { scores[j]=scores[k] }
	}
	return scores
}

// FitAffineRobust chooses per group among identity, least-squares, scale-only and offset-only""")
    replace("""		type cand struct{ a, c float32 }
		a0, c0 := s.solve(0)
		as, _ := s.solve(1)
		_, co := s.solve(2)
		cands := []cand{{1, 0}, {ncNumcore_roundCoef(a0, prec), ncNumcore_roundCoef(c0, prec)}, {ncNumcore_roundCoef(as, prec), 0}, {1, ncNumcore_roundCoef(co, prec)}}
		best, bc := cands[0], ncNumcore_groupCost(tdt, base, target, lo, hi, stride, 1, 0)
		for _, c := range cands[1:] {
			if cc := ncNumcore_groupCost(tdt, base, target, lo, hi, stride, c.a, c.c); cc < bc {
				best, bc = c, cc
			}
		}""", """		a0, c0 := s.solve(0)
		as, _ := s.solve(1)
		_, co := s.solve(2)
		cands := [4]ncNumcore_affChoice{{1, 0}, {ncNumcore_roundCoef(a0, prec), ncNumcore_roundCoef(c0, prec)}, {ncNumcore_roundCoef(as, prec), 0}, {1, ncNumcore_roundCoef(co, prec)}}
		scores:=ncNumcore_affCosts(tdt,base,target,lo,hi,stride,cands)
		pick:=0
		for j:=1;j<len(scores);j++ {
			if scores[j]<scores[pick] {pick=j}
		}
		best:=cands[pick]""")

def fusedhist():
    replace("""// NRCEncode codes residual words against prediction exponents with the best configuration.""", """// Count each residual length once. The per-context tables also synthesize the
// one-context tables by integer summation; entropy accumulation keeps native order.
func ncNumcore_nrcEstimates(w int,resid []byte,er []uint8,n int) [4]float64 {
	const syms = ncNumcoreNRCSyms
	var counts [2][4][syms]int
	var totals [4]int
	raw:=0
	for i:=0;i<n;i++ {
		lenBits:=ncNumcoreBitlen(ncNumcoreLE(resid,w,i))
		x:=int(er[i])>>4
		counts[0][x][lenBits+int(er[i])]++
		counts[1][x][lenBits]++
		totals[x]++
		raw+=max(0,lenBits-1)
	}
	var e [4]float64
	for kind:=0;kind<2;kind++ {
		b0,b4:=float64(raw),float64(raw)
		t0,t4:=0,0
		for j:=0;j<syms;j++ {
			v:=counts[kind][0][j]+counts[kind][1][j]+counts[kind][2][j]+counts[kind][3][j]
			if v>0 {
				b0-=float64(v)*math.Log2(float64(v)/float64(n))
				t0+=3
			}
		}
		for x,tot:=range totals {
			for j,v:=range counts[kind][x] {
				_ = j // increasing symbol order matches the standalone estimate
				if v>0 {
					b4-=float64(v)*math.Log2(float64(v)/float64(tot))
					t4+=3
				}
			}
		}
		e[kind]=b0/8+float64(t0)
		e[kind+2]=b4/8+float64(t4)
	}
	return e
}

// NRCEncode codes residual words against prediction exponents with the best configuration.""")
    replace("""	for _, c := range []ncNumcore_nrcCfg{{true, 1}, {false, 1}, {true, 4}, {false, 4}} {
		if e := ncNumcore_nrcEstimate(c, w, resid, er, n); e < bestE {""", """	est:=ncNumcore_nrcEstimates(w,resid,er,n)
	for i, c := range []ncNumcore_nrcCfg{{true, 1}, {false, 1}, {true, 4}, {false, 4}} {
		if e := est[i]; e < bestE {""")
    replace("""			for j,v:=range counts[kind][x] {
				_ = j // increasing symbol order matches the standalone estimate""", """			for _,v:=range counts[kind][x] {""")

def encodebook():
    replace("""func ncNumcore_appendFreqs(b []byte, f []uint16) []byte {""", """// The encoder needs only frequencies and interval starts, not a decoded-slot table.
func ncNumcore_newEncodeTab(freq []uint16) (*ncNumcore_ransTab,error) {
	t:= &ncNumcore_ransTab{freq:freq,start:make([]uint16,len(freq)+1)}
	n:=0
	for i,f:=range freq {
		t.start[i]=uint16(n)
		n+=int(f)
		if n>ncNumcore_ransM {return nil,ncNumcoreErrCorrupt}
	}
	if n!=0 && n!=ncNumcore_ransM {return nil,ncNumcoreErrCorrupt}
	t.start[len(freq)]=uint16(n)
	return t,nil
}

func ncNumcore_appendFreqs(b []byte, f []uint16) []byte {""")
    replace("""	f := ncNumcore_normFreqs(cnt)
	tab, err := ncNumcore_newTab(f)
	if err != nil {
		return nil, false
	}
	out := ncNumcore_appendFreqs(nil, f)""", """	f := ncNumcore_normFreqs(cnt)
	tab, err := ncNumcore_newEncodeTab(f)
	if err != nil {
		return nil, false
	}
	out := ncNumcore_appendFreqs(nil, f)""")
    replace("""		hdr = ncNumcore_appendFreqs(hdr, f)
		tabs[i], _ = ncNumcore_newTab(f)""", """		hdr = ncNumcore_appendFreqs(hdr, f)
		tabs[i], _ = ncNumcore_newEncodeTab(f)""")

def fpscratch():
    replace("""	cnt := make([]uint32, 1<<eb)
	syms := make([]uint8, n)
	rawN := uint(8*w) - eb""","""	cnt := make([]uint32, 1<<eb)
	rawN := uint(8*w) - eb""")
    replace("""		e := (v >> sh) & (1<<eb - 1)
		syms[i] = uint8(e)
		cnt[e]++""","""		e := (v >> sh) & (1<<eb - 1)
		cnt[e]++""")
    replace("""	for i := n - 1; i >= 0; i-- {
		s := int(syms[i])
		enc.put(i&1, uint32(tab.freq[s]), uint32(tab.start[s]))
	}""","""	for i := n - 1; i >= 0; i-- {
		s := int((ncNumcoreLE(words,w,i)>>sh)&(1<<eb-1))
		enc.put(i&1, uint32(tab.freq[s]), uint32(tab.start[s]))
	}""")

def orthcols():
    global s
    a=s.index('func ncNumcore_svdTrunc(')
    b=s.index('// orth orthonormalizes',a)
    old=s[a:b]
    new=old.replace("""	mulD(om, k, Q)
	ncNumcore_orth(Q, rows, k)""","""	var orthScratch []float64
	if k>=8 && max(rows,cols)>=128 {
		orthScratch=make([]float64,max(rows,cols)*k)
	}
	mulD(om, k, Q)
	ncNumcore_orthCols(Q,rows,k,orthScratch)""").replace("ncNumcore_orth(W, cols, k)","ncNumcore_orthCols(W,cols,k,orthScratch)").replace("ncNumcore_orth(Q, rows, k)","ncNumcore_orthCols(Q,rows,k,orthScratch)")
    if new==old: raise RuntimeError("SVD block not found")
    s=s[:a]+new+s[b:]
    replace("""// jacobiEig diagonalizes the symmetric k x k matrix A; returns eigenvalues and column eigenvectors.""","""// Compute the same modified Gram-Schmidt reductions in order, but make
// the strided column passes contiguous using one caller-owned scratch matrix.
func ncNumcore_orthCols(X []float64,m,k int,S []float64) {
	if len(S)<m*k || m<128 {
		ncNumcore_orth(X,m,k)
		return
	}
	for row:=0;row<m;row++ {
		x:=X[row*k:(row+1)*k]
		for c,v:=range x {S[c*m+row]=v}
	}
	for c:=0;c<k;c++ {
		x:=S[c*m:(c+1)*m]
		for p:=0;p<c;p++ {
			y:=S[p*m:(p+1)*m]
			var d float64
			for i,v:=range x {d += v*y[i]}
			for i:=range x {x[i] -= d*y[i]}
		}
		var nn float64
		for _,v:=range x {nn += v*v}
		nn=math.Sqrt(nn)
		if nn<1e-30 {
			clear(x)
			continue
		}
		for i:=range x {x[i]/=nn}
	}
	for row:=0;row<m;row++ {
		x:=X[row*k:(row+1)*k]
		for c:=range x {x[c]=S[c*m+row]}
	}
}

// jacobiEig diagonalizes the symmetric k x k matrix A; returns eigenvalues and column eigenvectors.""")

def unroll():
    a="""				for c := 0; c < kk; c++ {
					o[c] += d * x[c]
				}"""
    b="""				c:=0
				for ; c+3<kk;c+=4 {
					o[c] += d*x[c]
					o[c+1] += d*x[c+1]
					o[c+2] += d*x[c+2]
					o[c+3] += d*x[c+3]
				}
				for ;c<kk;c++ {o[c]+=d*x[c]}"""
    global s
    if s.count(a)!=2: raise RuntimeError("unexpected pair of axpy loops")
    s=s.replace(a,b)

def ctxlean():
    replace("""	syms := make([]uint8, n)
	ctxAt := make([]uint8, n)
	for i := 0; i < n; i++ {""", """	syms := make([]uint8, n)
	for i := 0; i < n; i++ {""")
    replace("""		x := ncNumcore_nrcCtx(c, er[i])
		ctxAt[i] = uint8(x)
		cnt[x][sy]++""","""		x := ncNumcore_nrcCtx(c, er[i])
		cnt[x][sy]++""")
    replace("t := tabs[ctxAt[i]]", "t := tabs[ncNumcore_nrcCtx(c,er[i])]")

def estcache():
    replace("""var e [4]float64
	for kind:=0;kind<2;kind++ {""", """var e [4]float64
	// Same operands and summation order. Only repeated short bin counts
	// share Log2 results, independently per context and total.
	var cached [5][64]float64
	logp:=func(row,v,tot int)float64{
		if v>=len(cached[row]) {return math.Log2(float64(v)/float64(tot))}
		p:=cached[row][v]
		if p==0 {
			p=math.Log2(float64(v)/float64(tot))
			cached[row][v]=p
		}
		return p
	}
	for kind:=0;kind<2;kind++ {""")
    replace("b0-=float64(v)*math.Log2(float64(v)/float64(n))","b0-=float64(v)*logp(4,v,n)")
    replace("b4-=float64(v)*math.Log2(float64(v)/float64(tot))","b4-=float64(v)*logp(x,v,tot)")

def fpword():
    replace("""	raw := make([]byte, 0, n*int(rawN)/8+8)
	var acc uint64
	var nacc uint
	lowMask := uint32(1)<<sh - 1
	for i := 0; i < n; i++ {
		v := ncNumcoreLE(words, w, i)
		e := (v >> sh) & (1<<eb - 1)
		cnt[e]++
		r := v&lowMask | (v>>(sh+eb))<<sh
		acc |= uint64(r) << nacc
		nacc += rawN
		for nacc >= 8 {
			raw = append(raw, byte(acc))
			acc >>= 8
			nacc -= 8
		}
	}
	if nacc > 0 {
		raw = append(raw, byte(acc))
	}""","""	var raw []byte
	switch d {
	case ncNumcoreDBF16:
		raw=make([]byte,n)
		for i:=range raw {
			v:=binary.LittleEndian.Uint16(words[2*i:])
			cnt[(v>>7)&255]++
			raw[i]=byte(v&127|v>>8&128)
		}
	case ncNumcoreDF32:
		raw=make([]byte,n*3)
		for i:=0;i<n;i++ {
			v:=binary.LittleEndian.Uint32(words[4*i:])
			cnt[(v>>23)&255]++
			j:=3*i
			r:=raw[j:j+3]
			r[0],r[1],r[2]=byte(v),byte(v>>8),byte(v>>16&127|v>>24&128)
		}
	default:
		raw=make([]byte,0,n*int(rawN)/8+8)
		var acc uint64
		var nacc uint
		lowMask:=uint32(1)<<sh-1
		for i:=0;i<n;i++ {
			v:=ncNumcoreLE(words,w,i)
			cnt[(v>>sh)&(1<<eb-1)]++
			r:=v&lowMask|(v>>(sh+eb))<<sh
			acc|=uint64(r)<<nacc
			nacc+=rawN
			for nacc>=8 {
				raw=append(raw,byte(acc))
				acc>>=8
				nacc-=8
			}
		}
		if nacc>0 {raw=append(raw,byte(acc))}
	}""")

def narrow():
    replace("""	n := len(src) / 4
	dst = make([]byte, 2*n)
	for i := 0; i < n; i++ {
		b := binary.LittleEndian.Uint32(src[4*i:])""","""	n := len(src) / 4
	// Most ordinary F32 windows fail the exact narrowing test early.
	// Start on the stack rather than allocate the complete destination.
	var small [128]byte
	out:=small[:2*min(n,64)]
	for i := 0; i < n; i++ {
		b := binary.LittleEndian.Uint32(src[4*i:])""")
    replace("""		binary.LittleEndian.PutUint16(dst[2*i:], uint16(h))
	}
	return dst, true""","""		if i==64 {
			out=make([]byte,2*n)
			copy(out,small[:])
		}
		binary.LittleEndian.PutUint16(out[2*i:], uint16(h))
	}
	if n<=64 {
		return bytes.Clone(out),true
	}
	return out, true""")

def patchlead():
    replace("""			p = binary.AppendUvarint(p, uint64(b-last))
			p = append(p, want[b*by:(b+1)*by]...)""","""			if p==nil {
				// Reserve a maximum-length count before the first patch,
				// then prefix from the tail of that reservation.
				p=make([]byte,binary.MaxVarintLen64,2*binary.MaxVarintLen64+by)
			}
			p = binary.AppendUvarint(p, uint64(b-last))
			p = append(p, want[b*by:(b+1)*by]...)""")
    replace("""	p = append(binary.AppendUvarint(nil, uint64(n)), p...)
	if z := ncNumcore_deflateBytes(p); len(z)+4 < len(p) {""","""	var header [binary.MaxVarintLen64]byte
	k:=binary.PutUvarint(header[:],uint64(n))
	start:=binary.MaxVarintLen64-k
	copy(p[start:],header[:k])
	p=p[start:]
	if z := ncNumcore_deflateBytes(p); len(z)+4 < len(p) {""")

def rankbound():
    replace("""	if lowOK {
		delta:=ncNumcore_fitDelta(t.DT,b,tw)
		for _, r := range []int{1, 2, 4, 8, 16} {
			if r >= rows || r >= cols {
				break
			}
			try(ncNumcore_lowRankDelta(delta,cols,r,4,2,1))
		}
	}""","""	if lowOK {
		var delta []float32
		for _, r := range []int{1, 2, 4, 8, 16} {
			if r >= rows || r >= cols {
				break
			}
			// A rank-r predictor includes both factor arrays. Even
			// zero residual bits cannot beat their monotone byte floor.
			minBytes:= (float64(rows)+float64(cols))*float64(4*r)
			if minBytes>=best*0.97 {
				break
			}
			if delta==nil {
				delta=ncNumcore_fitDelta(t.DT,b,tw)
			}
			try(ncNumcore_lowRankDelta(delta,cols,r,4,2,1))
		}
	}""")

def narrowpre():
    replace("""	n := len(src) / 4
	dst = make([]byte, 2*n)
	for i := 0; i < n; i++ {
		b := binary.LittleEndian.Uint32(src[4*i:])""","""	n := len(src) / 4
	// A cheap prefix refusal avoids a full destination allocation on
	// ordinary non-narrowable float windows. Accepted/late cases still
	// write the full native conversion, including exact NaN payload rules.
	if n>=512 {
		prefix:=min(n,64)
		if to==ncNumcoreDBF16 {
			for i:=0;i<prefix;i++ {
				if binary.LittleEndian.Uint16(src[4*i:])!=0 {return nil,false}
			}
		} else {
			for i:=0;i<prefix;i++ {
				b:=binary.LittleEndian.Uint32(src[4*i:])
				h:=ncNumcoreF64ToF16(float64(math.Float32frombits(b)))
				if math.Float32bits(float32(ncNumcoreF16ToF64(h)))!=b {return nil,false}
			}
		}
	}
	dst = make([]byte, 2*n)
	for i := 0; i < n; i++ {
		b := binary.LittleEndian.Uint32(src[4*i:])""")

for name in sys.argv[3].split(","):
    globals()[name]()
Path(sys.argv[2]).write_text(s)
