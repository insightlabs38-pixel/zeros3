package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type git283Sink struct {
	plain bytes.Buffer
	units [][]byte
}

func (s *git283Sink) Plain(p []byte) error { _, e := s.plain.Write(p); return e }
func (s *git283Sink) Unit(i int, data []byte) error {
	if i != len(s.units) {
		return fmt.Errorf("unit order")
	}
	s.units = append(s.units, bytes.Clone(data))
	return nil
}

type git283Price struct {
	seen              map[[32]byte]bool
	raw, priced, refs int64
}

func (p *git283Price) add(data []byte) {
	h := sha256.Sum256(data)
	p.refs += 32 + int64(len(binary.AppendUvarint(nil, uint64(len(data)))))
	if !p.seen[h] {
		p.seen[h] = true
		p.raw += int64(len(data))
		p.priced += packPriceLen(data) + packRecordBytes
	}
}
func TestBacklogGit283LogicalEntries(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_283_ROOT")
	for _, family := range []string{"hiredis", "versioned"} {
		t.Run(family, func(t *testing.T) {
			var raw [2][]byte
			var p [2]*repGTPack
			for i, level := range []int{1, 9} {
				var e error
				raw[i], e = os.ReadFile(filepath.Join(root, fmt.Sprintf("%s-l%d.pack", family, level)))
				if e != nil {
					t.Fatal(e)
				}
				p[i], e = repGTParsePackAt(bytes.NewReader(raw[i]), int64(len(raw[i])), repGTSHA1, repGitLimits())
				if e != nil {
					t.Fatal(e)
				}
				if _, e = p[i].Resolve(); e != nil {
					t.Fatal(e)
				}
			}
			type pair struct {
				a, b int
				size int64
				id   string
			}
			var pairs []pair
			equal, changed, matched := 0, 0, 0
			for i, x := range p[0].Entries {
				if x.IsDelta() {
					continue
				}
				j := p[1].IndexOfID(x.ID)
				if j < 0 || p[1].Entries[j].IsDelta() {
					continue
				}
				matched++
				z1, e := p[0].ZlibBytes(i)
				if e != nil {
					t.Fatal(e)
				}
				z2, e := p[1].ZlibBytes(j)
				if e != nil {
					t.Fatal(e)
				}
				if bytes.Equal(z1, z2) {
					equal++
					continue
				}
				changed++
				if x.Size >= 4096 && x.Size <= 4<<20 {
					pairs = append(pairs, pair{i, j, x.Size, string(x.ID)})
				}
			}
			slices.SortFunc(pairs, func(a, b pair) int {
				if a.size < b.size {
					return -1
				}
				if a.size > b.size {
					return 1
				}
				return bytes.Compare([]byte(a.id), []byte(b.id))
			})
			if len(pairs) == 0 {
				t.Fatal("no eligible changed full entries")
			}
			selected := make([]pair, 0, 24)
			seen := map[int]bool{}
			var plainBudget int64
			for k := 0; k < min(24, len(pairs)); k++ {
				pos := 0
				if min(24, len(pairs)) > 1 {
					pos = k * (len(pairs) - 1) / (min(24, len(pairs)) - 1)
				}
				q := pairs[pos]
				if seen[q.a] || plainBudget+q.size > 12<<20 {
					continue
				}
				seen[q.a] = true
				plainBudget += q.size
				selected = append(selected, q)
			}
			alt := [2][]byte{bytes.Clone(raw[0]), bytes.Clone(raw[1])}
			stock, logical := git283Price{seen: map[[32]byte]bool{}}, git283Price{seen: map[[32]byte]bool{}}
			exact, held := 0, 0
			var addressed int64
			for _, q := range selected {
				var zs [2][]byte
				var sinks [2]git283Sink
				var ske [2][]byte
				var restored [2][]byte
				ok := true
				for k, index := range []int{q.a, q.b} {
					z, e := p[k].ZlibBytes(index)
					if e != nil {
						t.Fatal(e)
					}
					zs[k] = z
					if len(z) < 6 {
						t.Fatal("valid zlib framing")
					}
					st, rest, e := repIREncodeStream(bytes.NewReader(z[2:len(z)-4]), repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, Workers: 1, PlainHint: q.size}, &sinks[k])
					if e != nil || len(rest) != 0 || st == nil || st.PlainLen != q.size {
						ok = false
						break
					}
					if !bytes.Equal(repGTObjectID(p[k].Algo, p[k].Entries[index].Type, sinks[k].plain.Bytes()), p[k].Entries[index].ID) {
						t.Fatal("logical Git object identity")
					}
					var def bytes.Buffer
					e = repIRReconstructStream(&def, st.Skeleton, func(i int) ([]byte, error) {
						if i >= len(sinks[k].units) {
							return nil, fmt.Errorf("unit")
						}
						return sinks[k].units[i], nil
					}, bytes.NewReader(sinks[k].plain.Bytes()), repIRStreamDecodeOptions{Workers: 1})
					if e != nil || !bytes.Equal(def.Bytes(), z[2:len(z)-4]) {
						ok = false
						break
					}
					ske[k] = st.Skeleton
					restored[k] = append(append(bytes.Clone(z[:2]), def.Bytes()...), z[len(z)-4:]...)
					if !bytes.Equal(restored[k], z) {
						t.Fatal("exact original zlib framing")
					}
				}
				if !ok {
					held++
					continue
				}
				if !bytes.Equal(sinks[0].plain.Bytes(), sinks[1].plain.Bytes()) {
					t.Fatal("shared resolved object")
				}
				exact++
				for k, index := range []int{q.a, q.b} {
					stock.add(zs[k])
					logical.add(sinks[k].plain.Bytes())
					logical.add(ske[k])
					for _, u := range sinks[k].units {
						logical.add(u)
					}
					// Account for original zlib wrapper bytes in each exact recipe, as well
					// as reference bytes for each component.
					logical.refs += 6
					addressed += int64(len(zs[k]))
					en := p[k].Entries[index]
					copy(alt[k][en.ZOff:en.ZEnd], restored[k])
				}
			}
			if exact == 0 {
				t.Fatal("no exact transformed pair")
			}
			for k := range raw {
				if !bytes.Equal(alt[k], raw[k]) || sha256.Sum256(alt[k]) != sha256.Sum256(raw[k]) {
					t.Fatal("complete pack exact")
				}
			}
			t.Logf("family=%s packs=%d/%d actual_objects=%d/%d matched_full=%d equal_zlib=%d changed_zlib=%d eligible=%d selected=%d exact=%d fallback=%d addressed=%d stock_unique=%d stock_raw=%d stock_estimate=%d stockrefs=%d alt_unique=%d alt_raw=%d alt_estimate=%d altrefs=%d", family, len(raw[0]), len(raw[1]), len(p[0].Entries), len(p[1].Entries), matched, equal, changed, len(pairs), len(selected), exact, held, addressed, len(stock.seen), stock.raw, stock.priced, stock.refs, len(logical.seen), logical.raw, logical.priced, logical.refs)
		})
	}
}
