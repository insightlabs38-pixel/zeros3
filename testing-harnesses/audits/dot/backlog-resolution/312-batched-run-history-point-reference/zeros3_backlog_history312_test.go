package main

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type h312sample struct {
	k    int
	want *historyVersionEntry
}
type h312block struct{ run, block int }
type h312task struct {
	seq     int
	key, id string
	p       h310pointer
}

func h312Find(t *testing.T, b []byte, id string) (p h310pointer, valid bool) {
	t.Helper()
	u := func() uint64 {
		n, k := binary.Uvarint(b)
		if k <= 0 {
			t.Fatal("pointer index framing")
		}
		b = b[k:]
		return n
	}
	n := u()
	for i := uint64(0); i < n; i++ {
		if len(b) == 0 {
			t.Fatal("pointer list short")
		}
		flag := b[0]
		b = b[1:]
		if flag == 1 {
			if len(b) < 16 {
				t.Fatal("uuid")
			}
			got := string(nsAppendUUID(nil, b[:16]))
			b = b[16:]
			p := h310pointer{int(u()), int(u()), int(u()), u()}
			if got == id {
				return p, true
			}
		} else if flag == 0 {
			l := u()
			if l > uint64(len(b)) {
				t.Fatal("fallback bounds")
			}
			b = b[l:]
		} else {
			t.Fatal("invalid flag")
		}
	}
	return p, false
}
func h312Group(t *testing.T, v *h310index, ks []h310key, samples []h312sample) ([]*historyVersionEntry, int, int64) {
	t.Helper()
	groups := map[h312block][]h312task{}
	for i, x := range samples {
		k := ks[x.k]
		p, ok := h312Find(t, k.wire, x.want.versionID)
		if !ok {
			t.Fatal("covered pointer missing")
		}
		key := h312block{p.run, p.block}
		groups[key] = append(groups[key], h312task{i, k.key, x.want.versionID, p})
	}
	order := make([]h312block, 0, len(groups))
	for k := range groups {
		order = append(order, k)
	}
	slices.SortFunc(order, func(a, b h312block) int {
		if a.run != b.run {
			return a.run - b.run
		}
		return a.block - b.block
	})
	out := make([]*historyVersionEntry, len(samples))
	var bytes int64
	for _, k := range order {
		run := v.runs[k.run]
		e := run.idx[k.block]
		data, err := decodeSealBlock(run.s.path, e)
		if err != nil {
			t.Fatal(err)
		}
		bytes += e.compLen
		for _, q := range groups[k] {
			row, _, err := h310ReadRow(data, q.p.off, q.p.prior)
			if err != nil {
				t.Fatal(err)
			}
			key, x, err := h310Archive(row)
			if err != nil || key != q.key || x == nil || x.versionID != q.id {
				t.Fatal("actual grouped row identity", err)
			}
			out[q.seq] = x
		}
	}
	return out, len(order), bytes
}
func TestBacklogHistory312(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_303_ROOT"), "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, keys := range []int{128, 512} {
		t.Run(fmt.Sprint(keys), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for gen := 0; gen < 3; gen++ {
				for i := 0; i < 4096; i++ {
					p := (i*7919 + gen*17) % (len(raw) - 1024)
					if _, e = seal199Put(s, "b", fmt.Sprintf("k%04d", i%keys), raw[p:p+512+i%512], "application/octet-stream", nil); e != nil {
						t.Fatal(e)
					}
				}
				s.sealSegments()
				if _, e = s.maintainJournalSeal(1); e != nil {
					t.Fatal(e)
				}
			}
			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			if _, e = sealJournalStoreFold(dir, false, true, 1); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			v := h310Build(t, s)
			g := s.ns.gen
			if g == nil {
				t.Fatal("native checkpoint")
			}
			var ks []h310key
			var covered []h312sample
			for i := 0; i < keys; i++ {
				key := nsKey("b", fmt.Sprintf("k%04d", i))
				_, p, disk, e := s.histSourceCK(key)
				if e != nil || !disk {
					t.Fatal(e)
				}
				rows, e := g.decodeHistory(p)
				if e != nil {
					t.Fatal(e)
				}
				k := h310key{key: key, row: append([]byte(nil), p...), versions: rows}
				w, _ := h310Encode(t, v, g, k)
				k.wire = w
				ks = append(ks, k)
				for _, x := range rows {
					if _, ok := v.bySeq[x.seq]; ok {
						covered = append(covered, h312sample{i, x})
					}
				}
			}
			if len(covered) < 1024 {
				t.Fatal("fixture coverage")
			}
			r := rand.New(rand.NewPCG(312, 7))
			for _, n := range []int{64, 256, 1024} {
				qs := make([]h312sample, n)
				for i := range qs {
					qs[i] = covered[r.IntN(len(covered))]
				}
				for rot := 0; rot < 2; rot++ {
					modes := []string{"native", "warm", "cold", "group"}
					if rot == 1 {
						slices.Reverse(modes)
					}
					for _, mode := range modes {
						at := time.Now()
						var answers []*historyVersionEntry
						var nblocks int
						var compressed int64
						inflated := sealBlocksInflated.Load()
						if mode == "group" {
							answers, nblocks, compressed = h312Group(t, v, ks, qs)
						} else {
							for _, q := range qs {
								k := ks[q.k]
								if mode == "native" {
									x, e := g.decodeHistoryPoint(k.row, q.want.versionID)
									if e != nil {
										t.Fatal(e)
									}
									answers = append(answers, x)
								} else {
									x := h310Lookup(t, v, g, k, q.want.versionID, mode == "cold")
									if len(x) != 1 {
										t.Fatal("point")
									}
									answers = append(answers, x[0])
									if mode == "cold" {
										p, ok := h312Find(t, k.wire, q.want.versionID)
										if !ok {
											t.Fatal("pointer")
										}
										nblocks++
										compressed += v.runs[p.run].idx[p.block].compLen
									}
								}
							}
						}
						wall := time.Since(at)
						if len(answers) != len(qs) {
							t.Fatal("answer count")
						}
						for i, x := range answers {
							if !h310Equal(x, qs[i].want) {
								t.Fatal("ordered exact point", i)
							}
						}
						t.Logf("keys=%d points=%d rotation=%d mode=%s decoder_counter_delta=%d explicitly_decoded_blocks=%d compressed_block_payload=%d wall=%s", keys, n, rot, mode, sealBlocksInflated.Load()-inflated, nblocks, compressed, wall)
					}
				}
			}
			q, e := s.Verify(true)
			if e != nil || !q.OK() {
				t.Fatal("native deep verify", e, q.Issues)
			}
		})
	}
}
