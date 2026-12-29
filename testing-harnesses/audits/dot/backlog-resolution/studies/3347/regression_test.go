package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"container/heap"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"math/bits"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

type sparseNat struct {
	hi, lo uint64
	wide   *big.Int
}

func (n sparseNat) bigValue() *big.Int {
	if n.wide != nil {
		return new(big.Int).Set(n.wide)
	}
	a := new(big.Int).SetUint64(n.hi)
	a.Lsh(a, 64)
	return a.Or(a, new(big.Int).SetUint64(n.lo))
}
func sparseProduct(a, b uint64) sparseNat { h, l := bits.Mul64(a, b); return sparseNat{hi: h, lo: l} }
func (n sparseNat) add(m sparseNat) sparseNat {
	if n.wide == nil && m.wide == nil {
		l, c := bits.Add64(n.lo, m.lo, 0)
		h, c := bits.Add64(n.hi, m.hi, c)
		if c == 0 {
			return sparseNat{hi: h, lo: l}
		}
	}
	return sparseNat{wide: new(big.Int).Add(n.bigValue(), m.bigValue())}
}
func (n sparseNat) cmp(m sparseNat) int {
	if n.wide != nil || m.wide != nil {
		return n.bigValue().Cmp(m.bigValue())
	}
	if n.hi < m.hi || n.hi == m.hi && n.lo < m.lo {
		return -1
	}
	if n.hi > m.hi || n.hi == m.hi && n.lo > m.lo {
		return 1
	}
	return 0
}
func (n sparseNat) sub(m sparseNat) (sparseNat, error) {
	if n.cmp(m) < 0 {
		return sparseNat{}, fmt.Errorf("negative squared distance")
	}
	if n.wide == nil && m.wide == nil {
		l, c := bits.Sub64(n.lo, m.lo, 0)
		h, _ := bits.Sub64(n.hi, m.hi, c)
		return sparseNat{hi: h, lo: l}, nil
	}
	return sparseNat{wide: new(big.Int).Sub(n.bigValue(), m.bigValue())}, nil
}

type sparseTerm struct{ col, value uint64 }
type sparseRow struct {
	id    uint64
	terms []sparseTerm
}
type sparsePosting struct{ row, value uint64 }
type sparseNorm struct {
	row  uint64
	norm sparseNat
}
type sparseCounts struct {
	rows, dims uint64
	norms      []sparseNorm
	posts      map[uint64][]sparsePosting
}

func sparseVectorNorm(v []sparseTerm, dims uint64) (sparseNat, error) {
	var n sparseNat
	for i, p := range v {
		if p.col >= dims || p.value == 0 || i > 0 && v[i-1].col >= p.col {
			return sparseNat{}, fmt.Errorf("noncanonical sparse vector")
		}
		n = n.add(sparseProduct(p.value, p.value))
	}
	return n, nil
}
func buildSparseCounts(rows, dims uint64, in []sparseRow, maxNonzero uint64) (*sparseCounts, error) {
	if dims == 0 {
		return nil, fmt.Errorf("sparse shape")
	}
	s := &sparseCounts{rows: rows, dims: dims, posts: map[uint64][]sparsePosting{}}
	var nnz uint64
	for i, r := range in {
		if r.id >= rows || i > 0 && in[i-1].id >= r.id {
			return nil, fmt.Errorf("sparse row identity")
		}
		if uint64(len(r.terms)) > maxNonzero-nnz {
			return nil, fmt.Errorf("sparse nonzero budget")
		}
		nnz += uint64(len(r.terms))
		n, e := sparseVectorNorm(r.terms, dims)
		if e != nil {
			return nil, e
		}
		if len(r.terms) == 0 {
			continue
		}
		s.norms = append(s.norms, sparseNorm{r.id, n})
		for _, p := range r.terms {
			s.posts[p.col] = append(s.posts[p.col], sparsePosting{r.id, p.value})
		}
	}
	return s, nil
}

type sparseRank struct {
	row uint64
	d   sparseNat
}

func sparseRankCmp(a, b sparseRank) int {
	if c := a.d.cmp(b.d); c != 0 {
		return c
	}
	if a.row < b.row {
		return -1
	}
	if a.row > b.row {
		return 1
	}
	return 0
}

type sparseHeap []sparseRank

func (h sparseHeap) Len() int           { return len(h) }
func (h sparseHeap) Less(i, j int) bool { return sparseRankCmp(h[i], h[j]) > 0 }
func (h sparseHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *sparseHeap) Push(x any)        { *h = append(*h, x.(sparseRank)) }
func (h *sparseHeap) Pop() any {
	b := *h
	n := len(b) - 1
	x := b[n]
	b[n] = sparseRank{}
	*h = b[:n]
	return x
}
func sparseAdmit(h *sparseHeap, k int, x sparseRank) {
	if len(*h) < k {
		heap.Push(h, x)
	} else if sparseRankCmp(x, (*h)[0]) < 0 {
		(*h)[0] = x
		heap.Fix(h, 0)
	}
}

type sparseQueryReceipt struct {
	hits               []sparseRank
	postings, zeroRows uint64
}

func (s *sparseCounts) search(q []sparseTerm, k, maxK int, maxTouched uint64) (sparseQueryReceipt, error) {
	var out sparseQueryReceipt
	if k <= 0 || k > maxK {
		return out, fmt.Errorf("sparse top-k budget")
	}
	qn, e := sparseVectorNorm(q, s.dims)
	if e != nil {
		return out, e
	}
	dots := map[uint64]sparseNat{}
	for _, p := range q {
		for _, x := range s.posts[p.col] {
			v, ok := dots[x.row]
			if !ok && uint64(len(dots)) >= maxTouched {
				return out, fmt.Errorf("sparse touched row budget")
			}
			dots[x.row] = v.add(sparseProduct(p.value, x.value))
			if out.postings == ^uint64(0) {
				return out, fmt.Errorf("sparse counter overflow")
			}
			out.postings++
		}
	}
	h := sparseHeap{}
	for _, r := range s.norms {
		dot := dots[r.row]
		d, e := r.norm.add(qn).sub(dot.add(dot))
		if e != nil {
			return sparseQueryReceipt{}, e
		}
		sparseAdmit(&h, k, sparseRank{r.row, d})
	}
	// Every omitted row is the exact zero vector. Only the first k zero rows
	// may win an exact stable tie; no iteration over a huge empty shape.
	at := uint64(0)
	left := k
	for _, r := range s.norms {
		for at < r.row && left > 0 {
			sparseAdmit(&h, k, sparseRank{at, qn})
			at++
			left--
			out.zeroRows++
		}
		if left == 0 {
			break
		}
		at = r.row + 1
	}
	for at < s.rows && left > 0 {
		sparseAdmit(&h, k, sparseRank{at, qn})
		at++
		left--
		out.zeroRows++
	}
	sort.Slice(h, func(i, j int) bool { return sparseRankCmp(h[i], h[j]) < 0 })
	out.hits = h
	return out, nil
}

type sparseFrame3347 struct {
	wire []byte
	rawN int
	sha  [32]byte
}

func frame3347(raw []byte) sparseFrame3347 {
	return sparseFrame3347{arrayZstd(raw, true), len(raw), sha256.Sum256(raw)}
}
func (f sparseFrame3347) decode() ([]byte, error) {
	x, e := arrayUnzstd(f.wire, int64(f.rawN))
	if e != nil {
		return nil, e
	}
	if len(x) != f.rawN || sha256.Sum256(x) != f.sha {
		return nil, fmt.Errorf("sparse native frame proof")
	}
	return x, nil
}
func uv3347(b []byte, at *int) (uint64, error) {
	if *at < 0 || *at >= len(b) {
		return 0, io.ErrUnexpectedEOF
	}
	v, n := binary.Uvarint(b[*at:])
	if n <= 0 {
		return 0, fmt.Errorf("sparse varint")
	}
	if len(binary.AppendUvarint(nil, v)) != n {
		return 0, fmt.Errorf("noncanonical sparse varint")
	}
	*at += n
	return v, nil
}
func TestBacklogNativeSparseStorage3347(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var oracle []struct {
		Corpus                string
		SourceSHA             string `json:"source_sha"`
		Documents, Dimensions uint64
		Heldout               []int
		QueryOracle           [][][]uint64 `json:"query_oracle"`
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3346/out/oracle.json")
	must(e)
	must(json.Unmarshal(b, &oracle))
	for _, o := range oracle {
		f, e := os.Open(filepath.Join("/workspace/scratch/59970b1bf780/zs-sparse3345", o.Corpus+".gz"))
		must(e)
		h := sha256.New()
		_, e = io.Copy(h, f)
		must(e)
		if fmt.Sprintf("%x", h.Sum(nil)) != o.SourceSHA {
			t.Fatal("actual source pin")
		}
		_, e = f.Seek(0, 0)
		must(e)
		gz, e := gzip.NewReader(f)
		must(e)
		r := bufio.NewReader(gz)
		var D, W, N uint64
		_, e = fmt.Fscan(r, &D, &W, &N)
		must(e)
		rows := make([][]sparseTerm, D)
		for i := uint64(0); i < N; i++ {
			var d, w, c uint64
			_, e = fmt.Fscan(r, &d, &w, &c)
			must(e)
			rows[d-1] = append(rows[d-1], sparseTerm{w - 1, c})
		}
		must(gz.Close())
		must(f.Close())
		held := map[int]bool{}
		for _, i := range o.Heldout {
			held[i] = true
		}
		var source []sparseRow
		var qs [][]sparseTerm
		for i, row := range rows {
			if held[i] {
				qs = append(qs, row)
			} else {
				source = append(source, sparseRow{uint64(len(source)), row})
			}
		}
		s, e := buildSparseCounts(o.Documents, W, source, N)
		must(e)
		start := time.Now()
		for _, block := range []int{32, 128} {
			var denseCost, csrCost int64
			for i := 0; i < len(source); i += block {
				part := source[i:min(i+block, len(source))]
				raw := make([]byte, len(part)*int(W)*2)
				var sparse []byte
				for j, row := range part {
					sparse = binary.AppendUvarint(sparse, uint64(len(row.terms)))
					prev := uint64(0)
					for k, p := range row.terms {
						if p.value > 65535 {
							t.Fatal("actual dense width")
						}
						binary.LittleEndian.PutUint16(raw[(j*int(W)+int(p.col))*2:], uint16(p.value))
						delta := p.col + 1
						if k > 0 {
							delta = p.col - prev
						}
						sparse = binary.AppendUvarint(sparse, delta)
						sparse = binary.AppendUvarint(sparse, p.value)
						prev = p.col
					}
				}
				a, c := frame3347(raw), frame3347(sparse)
				x, e := a.decode()
				must(e)
				y, e := c.decode()
				must(e)
				if !bytes.Equal(x, raw) || !bytes.Equal(y, sparse) {
					t.Fatal("actual native dense/CSR replay")
				}
				denseCost += int64(len(a.wire) + 48)
				csrCost += int64(len(c.wire) + 48)
			}
			t.Logf("actual %s native row block=%d dense/CSR=%d/%d", o.Corpus, block, denseCost, csrCost)
		}
		// The norm stream covers nonzero rows only, exact canonical row delta and
		// unsigned arbitrary-width magnitude. Decoding is independent of source.
		var nraw []byte
		prev := uint64(0)
		for k, p := range s.norms {
			d := p.row + 1
			if k > 0 {
				d = p.row - prev
			}
			nraw = binary.AppendUvarint(nraw, d)
			v := p.norm.bigValue().Bytes()
			nraw = binary.AppendUvarint(nraw, uint64(len(v)))
			nraw = append(nraw, v...)
			prev = p.row
		}
		nf := frame3347(nraw)
		nr, e := nf.decode()
		must(e)
		var norms []sparseNorm
		at := 0
		prev = 0
		for at < len(nr) {
			d, e := uv3347(nr, &at)
			must(e)
			n, e := uv3347(nr, &at)
			must(e)
			if d == 0 || n == 0 || n > uint64(len(nr)-at) || nr[at] == 0 {
				t.Fatal("norm encoding")
			}
			id := d - 1
			if len(norms) > 0 {
				id = prev + d
			}
			v := new(big.Int).SetBytes(nr[at : at+int(n)])
			at += int(n)
			norms = append(norms, sparseNorm{id, sparseNat{wide: v}})
			prev = id
		}
		if len(norms) != len(s.norms) {
			t.Fatal("norm rows")
		}
		for _, span := range []uint64{8, 32, 128} {
			var frames []sparseFrame3347
			var store int64
			reconstructed := make([][]sparseTerm, len(source))
			for w := uint64(0); w < W; w += span {
				var raw []byte
				for v := w; v < min(w+span, W); v++ {
					col := s.posts[v]
					raw = binary.AppendUvarint(raw, uint64(len(col)))
					prev := uint64(0)
					for i, p := range col {
						d := p.row + 1
						if i > 0 {
							d = p.row - prev
						}
						raw = binary.AppendUvarint(raw, d)
						raw = binary.AppendUvarint(raw, p.value)
						prev = p.row
					}
				}
				f := frame3347(raw)
				frames = append(frames, f)
				store += int64(len(f.wire) + 48)
				decoded, e := f.decode()
				must(e)
				at := 0
				for v := w; v < min(w+span, W); v++ {
					n, e := uv3347(decoded, &at)
					must(e)
					var prev uint64
					for i := uint64(0); i < n; i++ {
						d, e := uv3347(decoded, &at)
						must(e)
						c, e := uv3347(decoded, &at)
						must(e)
						id := d - 1
						if i > 0 {
							id = prev + d
						}
						if d == 0 || c == 0 || id >= o.Documents {
							t.Fatal("postings geometry")
						}
						reconstructed[id] = append(reconstructed[id], sparseTerm{v, c})
						prev = id
					}
				}
				if at != len(decoded) {
					t.Fatal("trailing posting data")
				}
			}
			for i, row := range source {
				if len(row.terms) != len(reconstructed[i]) {
					t.Fatal("native CSC exact count")
				}
				for j, v := range row.terms {
					if v != reconstructed[i][j] {
						t.Fatal("native CSC exact source")
					}
				}
			}
			for _, nq := range []int{1, 8, 32} {
				needed := map[uint64]bool{}
				wanted := make([]map[uint64]uint64, nq)
				dots := make([]map[uint64]sparseNat, nq)
				for j, q := range qs[:nq] {
					wanted[j] = map[uint64]uint64{}
					dots[j] = map[uint64]sparseNat{}
					for _, v := range q {
						needed[v.col/span] = true
						wanted[j][v.col] = v.value
					}
				}
				read := int64(len(nf.wire) + len(frames)*48)
				var ops uint64
				for g, f := range frames {
					if !needed[uint64(g)] {
						continue
					}
					read += int64(len(f.wire))
					d, e := f.decode()
					must(e)
					at := 0
					for v := uint64(g) * span; v < min(uint64(g+1)*span, W); v++ {
						n, e := uv3347(d, &at)
						must(e)
						var prev uint64
						for i := uint64(0); i < n; i++ {
							delta, e := uv3347(d, &at)
							must(e)
							c, e := uv3347(d, &at)
							must(e)
							id := delta - 1
							if i > 0 {
								id = prev + delta
							}
							prev = id
							for j, q := range wanted {
								if val := q[v]; val != 0 {
									dots[j][id] = dots[j][id].add(sparseProduct(val, c))
									ops++
								}
							}
						}
					}
					if at != len(d) {
						t.Fatal("query posting extent")
					}
				}
				for j, q := range qs[:nq] {
					qn, e := sparseVectorNorm(q, W)
					must(e)
					h := sparseHeap{}
					for _, r := range norms {
						dot := dots[j][r.row]
						v, e := r.norm.add(qn).sub(dot.add(dot))
						must(e)
						sparseAdmit(&h, 10, sparseRank{r.row, v})
					}
					var zrow uint64
					left := 10
					for _, r := range norms {
						for zrow < r.row && left > 0 {
							sparseAdmit(&h, 10, sparseRank{zrow, qn})
							zrow++
							left--
						}
						if left == 0 {
							break
						}
						zrow = r.row + 1
					}
					for zrow < o.Documents && left > 0 {
						sparseAdmit(&h, 10, sparseRank{zrow, qn})
						zrow++
						left--
					}
					sort.Slice(h, func(i, k int) bool { return sparseRankCmp(h[i], h[k]) < 0 })
					if len(h) != 10 {
						t.Fatal("actual rank count")
					}
					for i, v := range h {
						want := o.QueryOracle[j][i]
						if v.row != want[1] || v.d.bigValue().Cmp(new(big.Int).SetUint64(want[0])) != 0 {
							t.Fatal("native compressed postings exact result", o.Corpus, span, nq, j, i)
						}
					}
				}
				t.Logf("actual %s native CSC span=%d queries=%d stored=%d logical=%d groups=%d/%d dot=%d", o.Corpus, span, nq, store+int64(len(nf.wire)), read, len(needed), len(frames), ops)
			}
		}
		t.Logf("actual %s native comparator elapsed=%v", o.Corpus, time.Since(start))
	}
}
