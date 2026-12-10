package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"testing"
)

type lrZTMem map[[32]byte][]byte

func (r lrZTMem) Size(id [32]byte) (int64, error) {
	b, ok := r[id]
	if !ok {
		return 0, errRepMissing
	}
	return int64(len(b)), nil
}
func (r lrZTMem) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	b, ok := r[id]
	if !ok {
		return 0, errRepMissing
	}
	return bytes.NewReader(b).ReadAt(p, off)
}
func lrZTMixed(t *testing.T, entries []lrZipEntry) []byte {
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	total := 0
	for i, x := range entries {
		if total >= 3<<20 || i >= 192 {
			break
		}
		total += len(x.body)
		mode := uint16(zip.Deflate)
		if i%7 == 0 {
			mode = zip.Store
		}
		w, e := z.CreateHeader(&zip.FileHeader{Name: x.name, Method: mode})
		mustOK(t, e)
		_, e = w.Write(x.body)
		mustOK(t, e)
	}
	mustOK(t, z.Close())
	return out.Bytes()
}
func lrZTCuts(t *testing.T, b []byte, threshold int) []int {
	t.Helper()
	ans := []int{0}
	p := 0
	u := func() int {
		if p > len(b) {
			t.Fatal("short table position")
		}
		v, n := binary.Uvarint(b[p:])
		if n <= 0 || v > uint64(1)<<31 {
			t.Fatal("bad table integer")
		}
		p += n
		return int(v)
	}
	take := func(n int) {
		if n < 0 || n > len(b)-p {
			t.Fatal("short descriptor")
		}
		p += n
	}
	count := u()
	for range count {
		start := p
		if p >= len(b) {
			t.Fatal("missing kind")
		}
		kind := b[p]
		p++
		switch kind {
		case zipSegRaw:
			take(u())
		case zipSegStored:
			_ = u()
		case zipSegDeflate:
			_ = u()
			_ = u()
			take(u())
			n := u()
			for range n {
				take(u())
			}
			if threshold > 0 && p-start >= threshold {
				if start > ans[len(ans)-1] {
					ans = append(ans, start)
				}
				ans = append(ans, p)
			}
		default:
			t.Fatal("unexpected segment")
		}
	}
	if p != len(b) {
		t.Fatal("table not fully consumed")
	}
	if p > ans[len(ans)-1] {
		ans = append(ans, p)
	}
	return ans
}

type lrZTBill struct{ meta, body map[[32]byte]int64 }

func TestLRZipTable(t *testing.T) {
	sets := []struct {
		family, prefix string
		n              []string
	}{
		{"curl", "lib/", []string{"curl-8_10_1", "curl-8_15_0", "curl-8_17_0"}},
		{"nginx", "src/", []string{"release-1.26.3", "release-1.28.0", "release-1.29.4"}},
		{"jq", "src/", []string{"jq-1.6", "jq-1.7", "jq-1.8.1"}},
	}
	for _, f := range sets {
		t.Run(f.family, func(t *testing.T) {
			rows := [3][]lrZTBill{}
			price := map[[32]byte]int64{}
			for _, name := range f.n {
				raw := lrZTMixed(t, lrZipEntries(t, name, f.prefix))
				l := newAuthLab(t)
				l.put("s.zip", raw)
				root, can, e := l.s.repConstructCanon(l.man("s.zip"), nil, 0, nil, false)
				mustOK(t, e)
				s := l.s.newRepSource(root.Descs, nil)
				env := &repEnv{Src: s, Limits: repProdLimits}
				base, e := env.open(root.Rep)
				mustOK(t, e)
				if base.Rep.Kind != repKindZip {
					t.Fatal("native ZIP required")
				}
				table, e := readTable(base, len(base.Rep.Members)-1, zipMaxTable+16)
				mustOK(t, e)
				body, e := io.ReadAll(io.NewSectionReader(can.File, 0, can.Size))
				mustOK(t, e)
				bodyBill := map[[32]byte]int64{}
				lrZipPrice(t, body, price, bodyBill)
				for arm, threshold := range []int{0, 8 << 10, 32 << 10} {
					pos := lrZTCuts(t, table, threshold)
					mem := lrZTMem{}
					meta := map[[32]byte]int64{}
					var members []repMember
					add := func(b []byte) [32]byte {
						id := sha256.Sum256(b)
						mem[id] = bytes.Clone(b)
						meta[id] = packPriceLen(b) + packRecordBytes
						return id
					}
					var concat bytes.Buffer
					for i, o := range pos[:len(pos)-1] {
						chunker := newCDCChunker(bytes.NewReader(table[o:pos[i+1]]))
						for {
							b, e := chunker.nextView()
							if e == io.EOF {
								break
							}
							mustOK(t, e)
							concat.Write(b)
							members = append(members, repMember{Role: repStored, SHA: add(b), Size: int64(len(b))})
						}
						chunker.release()
					}
					if !bytes.Equal(table, concat.Bytes()) {
						t.Fatal("table concatenation differs")
					}
					if arm == 0 {
						if len(members) != len(base.Rep.Members)-1 {
							t.Fatal("baseline CDC differs")
						}
						for i, m := range members {
							if m.SHA != base.Rep.Members[i].SHA || m.Size != base.Rep.Members[i].Size {
								t.Fatal("baseline native member mismatch")
							}
						}
					}
					tableRows := len(members)
					members = append(members, base.Rep.Members[len(base.Rep.Members)-1])
					adjusted := *base.Rep
					adjusted.Members = members
					adjusted.Recipe = binary.AppendUvarint(nil, uint64(len(members)-1))
					wire, e := adjusted.marshal()
					mustOK(t, e)
					id := add(wire)
					shadow := *root
					shadow.Rep = id
					rootBytes, e := shadow.marshal()
					mustOK(t, e)
					add(rootBytes)
					if arm == 0 && root.Rep != id {
						t.Fatal("baseline representation identity differs")
					}
					restore := &repEnv{Src: mem, Limits: repProdLimits, Body: func(want [32]byte, n int64) (io.ReaderAt, error) {
						if want != can.SHA || n != int64(len(body)) {
							return nil, errRepMissing
						}
						return bytes.NewReader(body), nil
					}}
					var out bytes.Buffer
					n, d, e := restore.reconstruct(id, &out)
					mustOK(t, e)
					want := sha256.Sum256(raw)
					if n != int64(len(raw)) || d != want || !bytes.Equal(raw, out.Bytes()) {
						t.Fatal("shadow ZIP replay differs")
					}
					rows[arm] = append(rows[arm], lrZTBill{meta, bodyBill})
					t.Logf("LRZT family=%s release=%s arm=%d table=%d cuts=%d members=%d sha=%x", f.family, name, arm, len(table), len(pos)-2, tableRows, d)
				}
				s.close()
				can.close()
			}
			for arm, hs := range rows {
				for _, k := range []int{1, 3} {
					mr, br := map[[32]byte]int64{}, map[[32]byte]int64{}
					for _, h := range hs[len(hs)-k:] {
						for id, p := range h.meta {
							mr[id] = p
						}
						for id, p := range h.body {
							br[id] = p
						}
					}
					var m, b, cross int64
					for id, p := range mr {
						m += p
						if _, ok := br[id]; ok {
							cross += p
						}
					}
					for _, p := range br {
						b += p
					}
					t.Logf("LRZT family=%s retain=%d arm=%d meta=%d body=%d overlap=%d total=%d counts=%s", f.family, k, arm, m, b, cross, m+b-cross, fmt.Sprintf("%d/%d", len(mr), len(br)))
				}
			}
		})
	}
}
