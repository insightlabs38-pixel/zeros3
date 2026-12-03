//go:build df25bench

package main

// DF25 residual screen (research, not a regression test): how much smaller an XD program gets when the
// literal gaps next to exact COPY runs are coded as residuals against the continued base diagonal
// (bsdiff-style approximate copies). Same matcher, same framing, same DEFLATE as the native envelope.
//   ZEROS3_DF25_PAIRS="base1:target1,base2:target2,..." go test -tags df25bench -run TestDF25ResidualScreen -v

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// df25Extend scores extending a diagonal over target t from base b: the best length maximizing 2*matches-len.
func df25Extend(t, b []byte, back bool) int {
	n := min(len(t), len(b))
	best, bestScore, score := 0, 0, 0
	for k := 1; k <= n; k++ {
		ti, bi := k-1, k-1
		if back {
			ti, bi = len(t)-k, len(b)-k
		}
		if t[ti] == b[bi] {
			score += 1
		} else {
			score -= 1
		}
		if score > bestScore {
			best, bestScore = k, score
		}
	}
	return best
}

type df25Op struct {
	xdOp
	diff bool
}

// df25Approx turns each literal gap's diagonal-continuing prefix and suffix into residual ops.
func df25Approx(bases [][]byte, ops []xdOp, target []byte) []df25Op {
	var out []df25Op
	for i, o := range ops {
		if o.base >= 0 || o.n == 0 {
			out = append(out, df25Op{xdOp: o})
			continue
		}
		t0, t1 := o.tpos, o.tpos+o.n
		lf, lb := 0, 0
		var pb, nb int
		var pe, ns int64
		if i > 0 && ops[i-1].base >= 0 {
			p := ops[i-1]
			pb, pe = p.base, p.off+p.n
			if pe < int64(len(bases[pb])) {
				lf = df25Extend(target[t0:t1], bases[pb][pe:], false)
			}
		}
		if i+1 < len(ops) && ops[i+1].base >= 0 {
			nx := ops[i+1]
			nb, ns = nx.base, nx.off
			if ns > 0 {
				lb = df25Extend(target[t0:t1], bases[nb][:ns], true)
			}
		}
		if lf+lb > int(o.n) { // overlap: give the shared part to the better-scoring side
			lb = int(o.n) - lf
		}
		if lf > 0 {
			out = append(out, df25Op{xdOp{tpos: t0, n: int64(lf), base: pb, off: pe}, true})
		}
		if mid := int(o.n) - lf - lb; mid > 0 {
			out = append(out, df25Op{xdOp{tpos: t0 + int64(lf), n: int64(mid), base: -1, lit: target[t0+int64(lf) : t1-int64(lb)]}, false})
		}
		if lb > 0 {
			out = append(out, df25Op{xdOp{tpos: t1 - int64(lb), n: int64(lb), base: nb, off: ns - int64(lb)}, true})
		}
	}
	return out
}

// df25ProgLen is the framed, per-frame DEFLATEd program size (the native envelope payload rule), with DIFF ops
// (tag 2) carrying their residual inline. mode: 's' byte subtraction, 'x' xor.
func df25ProgLen(bases [][]byte, ops []df25Op, target []byte, span int64, mode byte) (total int64, diffBytes, nonzero int64) {
	var prog []byte
	var cur int64
	flush := func() {
		if cur == 0 {
			return
		}
		total += int64(min(len(xdDeflate(prog, 6)), len(prog))) + 12
		prog, cur = prog[:0], 0
	}
	for _, o := range ops {
		switch {
		case o.base < 0:
			prog = append(prog, 0)
			prog = binary.AppendUvarint(prog, uint64(o.n))
			prog = append(prog, o.lit...)
		case o.diff:
			prog = append(prog, 2)
			prog = binary.AppendUvarint(prog, uint64(o.base))
			prog = binary.AppendUvarint(prog, uint64(o.off))
			prog = binary.AppendUvarint(prog, uint64(o.n))
			b := bases[o.base][o.off : o.off+o.n]
			for k := range o.n {
				v := target[o.tpos+k]
				if mode == 'x' {
					v ^= b[k]
				} else {
					v -= b[k]
				}
				if v != 0 {
					nonzero++
				}
				prog = append(prog, v)
			}
			diffBytes += o.n
		default:
			prog = append(prog, 1)
			prog = binary.AppendUvarint(prog, uint64(o.base))
			prog = binary.AppendUvarint(prog, uint64(o.off))
			prog = binary.AppendUvarint(prog, uint64(o.n))
		}
		cur += o.n
		if cur >= span {
			flush()
		}
	}
	flush()
	return
}

// df25SplitLen codes each frame as three separately DEFLATEd streams (control, residual, literal), as bsdiff does.
func df25SplitLen(bases [][]byte, ops []df25Op, target []byte, span int64) (total int64) {
	var ctl, res, lit []byte
	var cur int64
	z := func(b []byte) int64 {
		if len(b) == 0 {
			return 0
		}
		return int64(min(len(xdDeflate(b, 6)), len(b))) + 3
	}
	flush := func() {
		if cur == 0 {
			return
		}
		total += z(ctl) + z(res) + z(lit) + 12
		ctl, res, lit, cur = ctl[:0], res[:0], lit[:0], 0
	}
	for _, o := range ops {
		switch {
		case o.base < 0:
			ctl = append(ctl, 0)
			ctl = binary.AppendUvarint(ctl, uint64(o.n))
			lit = append(lit, o.lit...)
		default:
			tag := byte(1)
			if o.diff {
				tag = 2
			}
			ctl = append(ctl, tag)
			ctl = binary.AppendUvarint(ctl, uint64(o.base))
			ctl = binary.AppendUvarint(ctl, uint64(o.off))
			ctl = binary.AppendUvarint(ctl, uint64(o.n))
			if o.diff {
				b := bases[o.base][o.off : o.off+o.n]
				for k := range o.n {
					res = append(res, target[o.tpos+k]-b[k])
				}
			}
		}
		cur += o.n
		if cur >= span {
			flush()
		}
	}
	flush()
	return
}

func TestDF25ResidualScreen(t *testing.T) {
	pairs := os.Getenv("ZEROS3_DF25_PAIRS")
	if pairs == "" {
		t.Skip("set ZEROS3_DF25_PAIRS")
	}
	span := (AuthPolicy{}).norm().FrameSpan
	for _, pr := range strings.Split(pairs, ",") {
		bp, tp, _ := strings.Cut(pr, ":")
		base, err1 := os.ReadFile(bp)
		target, err2 := os.ReadFile(tp)
		if err1 != nil || err2 != nil {
			t.Fatal(err1, err2)
		}
		x, err := dwDcoreBuildIndex([][]byte{base}, dwDcoreDefaultParams())
		if err != nil {
			t.Fatal(err)
		}
		ops := xdFromDw(x.Match(target))
		env, _, err := xdEncodeOps([]xdSrc{{data: base}}, ops, target, span)
		if err != nil {
			t.Fatal(err)
		}
		var lit int64
		exact := make([]df25Op, len(ops))
		for i, o := range ops {
			exact[i] = df25Op{xdOp: o}
			if o.base < 0 {
				lit += o.n
			}
		}
		bases := [][]byte{base}
		e, _, _ := df25ProgLen(bases, exact, target, span, 's')
		ap := df25Approx(bases, ops, target)
		var lit2 int64
		for _, o := range ap {
			if o.base < 0 {
				lit2 += o.n
			}
		}
		s, db, nz := df25ProgLen(bases, ap, target, span, 's')
		xr, _, _ := df25ProgLen(bases, ap, target, span, 'x')
		se, ss := df25SplitLen(bases, exact, target, span), df25SplitLen(bases, ap, target, span)
		row := map[string]any{"base": bp, "target": tp, "size": len(target), "native_envelope": len(env), "exact_proxy": e,
			"literal": lit, "approx_sub": s, "approx_xor": xr, "literal_after": lit2, "diff_bytes": db, "diff_nonzero": nz,
			"ratio_sub": float64(s) / float64(e), "split_exact": se, "split_sub": ss, "ops": len(ops), "approx_ops": len(ap)}
		b, _ := json.Marshal(row)
		t.Logf("DF25_SCREEN %s", b)
	}
}
