// Test-only small-vector erasure coding reference on owned healthy pack bytes.
package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func pow643(p byte, v int) byte {
	x := byte(1)
	for i := 0; i < v; i++ {
		x = protMul(x, p)
	}
	return x
}
func inverse643(a [][]byte) ([][]byte, bool) {
	n := len(a)
	m := make([][]byte, n)
	for i := range a {
		if len(a[i]) != n {
			return nil, false
		}
		m[i] = make([]byte, 2*n)
		copy(m[i], a[i])
		m[i][n+i] = 1
	}
	for i := 0; i < n; i++ {
		p := i
		for p < n && m[p][i] == 0 {
			p++
		}
		if p == n {
			return nil, false
		}
		m[i], m[p] = m[p], m[i]
		f := protInv(m[i][i])
		for j := i; j < 2*n; j++ {
			m[i][j] = protMul(m[i][j], f)
		}
		for k := 0; k < n; k++ {
			if k == i {
				continue
			}
			c := m[k][i]
			if c == 0 {
				continue
			}
			for j := i; j < 2*n; j++ {
				m[k][j] ^= protMul(c, m[i][j])
			}
		}
	}
	out := make([][]byte, n)
	for i := range m {
		out[i] = m[i][n:]
	}
	return out, true
}
func matrix643(n int) ([][]byte, []int) {
	const alpha = 2
	const m = 2
	groups := make([]int, n)
	pos := make([]int, n)
	at := 0
	for g := 0; g < alpha+1; g++ {
		size := n / (alpha + 1)
		if g < n%(alpha+1) {
			size++
		}
		for j := 0; j < size; j++ {
			groups[at] = g
			pos[at] = j + 1
			at++
		}
	}
	H := make([][]byte, m*alpha)
	for i := range H {
		H[i] = make([]byte, n*alpha)
	}
	for i := 0; i < n; i++ {
		for j := 0; j < alpha; j++ {
			v := pow643(2, (pos[i]*(alpha+1)+(groups[i]+1))*alpha+j+1)
			for z := 0; z < alpha; z++ {
				if groups[i] == z || j == z {
					H[z*m][i*alpha+j] = 1
					H[z*m+1][i*alpha+j] = v
				}
			}
		}
	}
	return H, groups
}
func submatrix643(H [][]byte, columns []int) [][]byte {
	a := make([][]byte, len(H))
	for i, r := range H {
		a[i] = make([]byte, len(columns))
		for j, k := range columns {
			a[i][j] = r[k]
		}
	}
	return a
}
func solve643(H [][]byte, known [][]byte, unknown []int, sub int) ([][]byte, bool) {
	inv, ok := inverse643(submatrix643(H, unknown))
	if !ok {
		return nil, false
	}
	rhs := make([][]byte, len(H))
	for i, row := range H {
		rhs[i] = make([]byte, sub)
		for j, c := range row {
			if c == 0 || known[j] == nil {
				continue
			}
			protMulAdd(rhs[i], known[j], c)
		}
	}
	out := make([][]byte, len(unknown))
	for i := range out {
		out[i] = make([]byte, sub)
		for j, c := range inv[i] {
			if c != 0 {
				protMulAdd(out[i], rhs[j], c)
			}
		}
	}
	return out, true
}
func TestBacklogLessVector643(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_643_TS"), "4.0.8.tgz"))
	if e != nil {
		t.Fatal(e)
	}
	old, oldMin := segTargetBytes, segMinSealBytes
	defer func() { segTargetBytes, segMinSealBytes = old, oldMin }()
	segTargetBytes, segMinSealBytes = 64<<20, 1
	off := 0
	for i, n := range []int{24 << 10, 96 << 10, 400 << 10, 1300 << 10, 3700 << 10} {
		if off+n > len(raw) {
			t.Fatal("insufficient actual corpus")
		}
		body := raw[off : off+n]
		off += n
		key := fmt.Sprintf("r/%06d", i)
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(n), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		s.sealSegments()
		ent, m, e := s.headServed("b", key)
		if e != nil || ent.size != int64(n) {
			t.Fatal("actual native source identity", e)
		}
		got, e := s.readServedRange(m, 0, ent.size)
		if e != nil || !bytes.Equal(got, body) {
			t.Fatal("actual original body", e)
		}
	}
	s.sealSegments()

	deep, e := s.Verify(true)
	if e != nil || !deep.OK() {
		t.Fatal("native source deep", e, deep.Issues)
	}
	files, e := listPackInventory(s.root, s.formatSnapshot().StoreFormatVersion)
	if e != nil || len(files) < 5 {
		t.Fatal("native real pack source", e, len(files))
	}
	type pack643 struct {
		path string
		n    int64
	}
	var packs []pack643
	for _, f := range files {
		fi, e := os.Stat(f.path)
		if e != nil {
			t.Fatal(e)
		}
		packs = append(packs, pack643{f.path, fi.Size()})
	}
	slices.SortFunc(packs, func(a, b pack643) int {
		if a.n < b.n {
			return -1
		}
		if a.n > b.n {
			return 1
		}
		return 0
	})
	for _, k := range []int{4, 6, 8} {
		t.Run(fmt.Sprint(k), func(t *testing.T) {
			n := k + 2
			H, groups := matrix643(n)
			rankCases := 0
			for i := 0; i < n; i++ {
				for j := i + 1; j < n; j++ {
					if _, ok := inverse643(submatrix643(H, []int{2 * i, 2*i + 1, 2 * j, 2*j + 1})); !ok {
						t.Fatal("GF whole column rank", n, i, j)
					}
					rankCases++
				}
			}
			for _, p := range packs {
				if _, _, e := verifyPackFile(p.path); e != nil {
					t.Fatal(e)
				}
				body, e := os.ReadFile(p.path)
				if e != nil || int64(len(body)) != p.n {
					t.Fatal(e)
				}
				sha := sha256.Sum256(body)
				g := protGeom{k: k, m: 2, slice: protDefaultSlice, size: p.n}
				L := int((g.colLen() + 8191) / 8192 * 8192)
				sub := L / 2
				columns := make([][]byte, 2*n)
				for i := 0; i < 2*k; i++ {
					columns[i] = make([]byte, sub)
					off := i * sub
					if off < len(body) {
						copy(columns[i], body[off:min(len(body), off+sub)])
					}
				}
				parity := []int{2 * k, 2*k + 1, 2*k + 2, 2*k + 3}
				start := time.Now()
				encoded, ok := solve643(H, columns, parity, sub)
				if !ok {
					t.Fatal("systematic encode matrix")
				}
				for i, p := range parity {
					columns[p] = encoded[i]
				}
				encodeWall := time.Since(start)
				// Check all extended stripe parity equations, including the dependent third.
				for z := 0; z < 3; z++ {
					for m := 0; m < 2; m++ {
						row := make([]byte, 2*n)
						for j := range row {
							if z < 2 {
								row[j] = H[z*2+m][j]
							} else {
								row[j] = H[m][j] ^ H[2+m][j]
							}
						}
						acc := make([]byte, sub)
						for j, c := range row {
							if c != 0 {
								protMulAdd(acc, columns[j], c)
							}
						}
						if !volIsZero(acc) {
							t.Fatal("whole vector parity equation")
						}
					}
				}
				full := sha256.New()
				remaining := len(body)
				for _, c := range columns[:2*k] {
					take := min(remaining, len(c))
					full.Write(c[:take])
					remaining -= take
				}
				if [32]byte(full.Sum(nil)) != sha {
					t.Fatal("systematic real packed bytes")
				}
				var read, baseRead, seeks int64
				var activeEconomics int
				var minRatio, maxRatio float64 = 1e9, 0
				start = time.Now()
				for lost := 0; lost < n; lost++ {
					z := groups[lost]
					E := make([][]byte, 2)
					for m := 0; m < 2; m++ {
						E[m] = make([]byte, 2*n)
						for j := range E[m] {
							if z < 2 {
								E[m][j] = H[z*2+m][j]
							} else {
								E[m][j] = H[m][j] ^ H[2+m][j]
							}
						}
					}
					known := make([][]byte, 2*n)
					var count, seek int
					for j := range known {
						if E[0][j] != 0 && j/2 != lost {
							known[j] = columns[j]
							count++
							if j%2 == 0 || known[j-1] == nil {
								seek++
							}
						}
					}
					unknown := []int{2 * lost, 2*lost + 1}
					out, ok := solve643(E, known, unknown, sub)
					if !ok || !bytes.Equal(out[0], columns[unknown[0]]) || !bytes.Equal(out[1], columns[unknown[1]]) {
						t.Fatal("exact single-column reconstruction", lost)
					}
					var available []int64
					for j := 0; j < n; j++ {
						if j != lost {
							available = append(available, g.colBytes(j))
						}
					}
					slices.Sort(available)
					var lower int64
					for _, v := range available[:k] {
						lower += v
					}
					v := int64(count * sub)
					if g.colBytes(lost) == 0 {
						continue
					}
					activeEconomics++
					read += v
					baseRead += lower
					seeks += int64(seek)
					if lower > 0 {
						ratio := float64(v) / float64(lower)
						minRatio = min(minRatio, ratio)
						maxRatio = max(maxRatio, ratio)
					}
				}
				repairWall := time.Since(start)
				// Full two-column mathematical erasure verification entirely in local scratch.
				for i := 0; i < n; i++ {
					for j := i + 1; j < n; j++ {
						missing := []int{2 * i, 2*i + 1, 2 * j, 2*j + 1}
						known := slices.Clone(columns)
						for _, m := range missing {
							known[m] = nil
						}
						data, ok := solve643(H, known, missing, sub)
						if !ok {
							t.Fatal("two-column inverse")
						}
						for a, m := range missing {
							if !bytes.Equal(data[a], columns[m]) {
								t.Fatal("exact two-column data oracle", i, j, m)
							}
						}
					}
				}
				var nativePayload, nativeHeader int64
				for i := 0; i < n; i++ {
					nativePayload += g.colBytes(i)
					if g.colBytes(i) > 0 {
						nativeHeader += g.fileLen(i, 1, false) - g.colBytes(i)
					}
				}
				t.Logf("local_less_reference k=%d m=2 alpha=2 source_pack=%d real_sha=%x subpacket=%d mds_rank_cases=%d single_exact=%d double_exact=%d native_nominal_payload=%d equal_padded_payload=%d sum_single_read_bytes=%d optimistic_rs_lower_bytes=%d read_ratio=%.6f min_ratio=%.6f max_ratio=%.6f mean_seek=%.2f active_native_columns=%d native_header_bytes=%d hypothetical_subpacket_digest_bytes=%d native_nominal_alloc=%d encode_wall=%s single_repair_wall=%s", k, len(body), sha, sub, rankCases, n, rankCases, nativePayload, n*L, read, baseRead, float64(read)/float64(baseRead), minRatio, maxRatio, float64(seeks)/float64(activeEconomics), activeEconomics, nativeHeader, int64(2*n)*((int64(sub)+g.slice-1)/g.slice)*32, g.allocated(false), encodeWall, repairWall)
			}
		})
	}
}
