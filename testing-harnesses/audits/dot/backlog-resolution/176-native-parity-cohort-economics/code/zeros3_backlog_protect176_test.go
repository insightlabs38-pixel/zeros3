package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type backlog176Pack struct {
	path, key  string
	size       int64
	birth, die int
	body       []byte
}

func backlog176Inventory(t *testing.T, s *Store, packs []backlog176Pack, epoch int) []backlog176Pack {
	t.Helper()
	var out []backlog176Pack
	for _, p := range packs {
		st, e := os.Stat(p.path)
		if os.IsNotExist(e) {
			if p.die > epoch {
				t.Fatal("live pack missing", p.key)
			}
			continue
		}
		if e != nil || st.Size() != p.size {
			t.Fatal("inventory mismatch", p.key, e)
		}
		out = append(out, p)
	}
	return out
}

type backlog176Cost struct {
	bytes, read, write int64
	groups, fallback   int
}

func backlog176Geom(group []backlog176Pack, cfg protectConfig) (protGeom, bool) {
	var total int64
	for _, p := range group {
		total += p.size
	}
	limit := min(cfg.K, max(cfg.M, int(min(total/cfg.Column, protMaxData))))
	var best protGeom
	for k := 1; k <= limit; k++ {
		g := protGeom{k: k, m: cfg.M, slice: cfg.Slice, size: total}
		var offset int64
		good := true
		for _, p := range group {
			old := cfg.geom(p.size)
			if g.k > g.m {
				if old.k <= old.m {
					columns := int((offset+p.size-1)/g.colLen() - offset/g.colLen() + 1)
					if columns > g.m {
						good = false
					}
				} else if g.colLen() < old.colLen() {
					good = false
				}
			}
			offset += p.size
		}
		if good && (best.k == 0 || g.allocated(true) < best.allocated(true)) {
			best = g
		}
	}
	return best, best.k != 0
}
func backlog176Price(active []backlog176Pack, mode string, prev map[string]bool) (backlog176Cost, map[string]bool) {
	cfg := protectConfig{K: 16, M: 2, Slice: 16 << 10, Column: 512 << 10}
	// Only birth order and physical sizes are known; no future retention oracle.
	rows := slices.Clone(active)
	slices.SortFunc(rows, func(a, b backlog176Pack) int {
		if a.birth != b.birth {
			return a.birth - b.birth
		}
		if a.size != b.size {
			if a.size > b.size {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.key, b.key)
	})
	next := map[string]bool{}
	var c backlog176Cost
	emit := func(group []backlog176Pack, g protGeom) {
		key := ""
		for _, p := range group {
			key += p.key + ";"
		}
		key += fmt.Sprintf("%d", g.k)
		next[key] = true
		cost := g.allocated(true)
		c.bytes += cost
		c.groups++
		if !prev[key] {
			c.read += g.size
			c.write += cost
		}
	}
	for i := 0; i < len(rows); {
		j := i + 1
		total := rows[i].size
		if mode != "per-pack" {
			for j < len(rows) && total+rows[j].size <= 8<<20 && (mode != "birth" || rows[j].birth == rows[i].birth) {
				total += rows[j].size
				j++
			}
		}
		group := rows[i:j]
		g, ok := backlog176Geom(group, cfg)
		var base int64
		for _, p := range group {
			base += cfg.geom(p.size).allocated(true)
		}
		if ok && g.allocated(true) < base && len(group) > 1 {
			emit(group, g)
		} else {
			if len(group) > 1 {
				c.fallback++
			}
			for _, p := range group {
				emit([]backlog176Pack{p}, cfg.geom(p.size))
			}
		}
		i = j
	}
	return c, next
}
func TestBacklogProtect176Trace(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	corpora := []string{"ingest84/corpus/real-cldr-crd-concat", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"}
	for _, corpus := range corpora {
		for _, pattern := range []string{"birth", "mixed", "long"} {
			t.Run(filepath.Base(corpus)+"/"+pattern, func(t *testing.T) {
				raw, e := os.ReadFile(filepath.Join(root, corpus))
				if e != nil {
					t.Fatal(e)
				}
				s, e := openStoreWith(t.TempDir(), true, nsCheckpointDefault(), true)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				var parts [][]byte
				seen := map[[32]byte]bool{}
				for off := 0; off+65536 <= len(raw); off += 65536 {
					q := raw[off : off+65536]
					h := sha256.Sum256(q)
					if !seen[h] {
						parts = append(parts, q)
						seen[h] = true
					}
				}
				next := 0
				var packs []backlog176Pack
				const epochs = 6
				prev := map[string]map[string]bool{}
				total := map[string]backlog176Cost{}
				for epoch := 0; epoch < epochs; epoch++ {
					for _, p := range packs {
						if p.die == epoch {
							if e = s.DeleteObject("b", p.key); e != nil {
								t.Fatal(e)
							}
							keep := 0
							plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: p.key, KeepLast: &keep})
							if e != nil {
								t.Fatal(e)
							}
							if e = s.ApplyHistoryPrune(&plan); e != nil {
								t.Fatal(e)
							}
						}
					}
					shape := []int{2, 3, 5, 7, 11, 15}
					if filepath.Base(corpus) == "zeros3" && os.Getenv("ZEROS3_PROTECT176_FIXED_SHAPES") != "1" {
						// Held-out pack geometry, not just different payload.
						shape = []int{1, 4, 6, 8, 12, 18}
						shape[epoch%len(shape)]++
					}
					for i, n := range shape {
						b, e := s.newPackBuilder(tierHot, nil, n)
						if e != nil {
							t.Fatal(e)
						}
						var refs []chunkRef
						var body bytes.Buffer
						if next+n > len(parts) {
							t.Fatal("corpus too short", next, n, len(parts))
						}
						for _, q := range parts[next : next+n] {
							h := sha256.Sum256(q)
							b.Add(h, q)
							refs = append(refs, chunkRef{SHA256: hex.EncodeToString(h[:]), Length: int64(len(q))})
							body.Write(q)
						}
						next += n
						path, entries, e := b.Finish()
						if e != nil {
							t.Fatal(e)
						}
						inf, e := s.publishPack(tierHot, path, entries)
						if e != nil {
							t.Fatal(e)
						}
						info, e := os.Stat(inf.path)
						if e != nil {
							t.Fatal(e)
						}
						key := fmt.Sprintf("k/%d/%d", epoch, i)
						q := body.Bytes()
						done := s.beginOp()
						_, e = s.commitIngested("b", key, ingestResult{chunks: refs, size: int64(len(q)), objSHA256: sha256.Sum256(q), etagMD5: md5.Sum(q)}, "application/octet-stream", nil, putCondition{})
						done()
						if e != nil {
							t.Fatal(e)
						}
						die := epochs + 1
						switch pattern {
						case "birth":
							if epoch%2 == 0 {
								die = epoch + 2
							}
						case "mixed":
							if (i+epoch)%2 == 0 {
								die = epoch + 1 + ((i + epoch) % 3)
							}
						case "long":
							if i == 0 {
								die = epoch + 3
							}
						}
						packs = append(packs, backlog176Pack{path: inf.path, key: key, size: info.Size(), birth: epoch, die: die, body: q})
					}
					rep, e := s.maintainOnline(context.Background(), MaintOptions{GC: true})
					if e != nil || !rep.LiveSetOK {
						t.Fatal("maintenance", e, rep.Deferred, rep.Issues)
					}
					live := backlog176Inventory(t, s, packs, epoch)
					ids := make([]string, len(live))
					var sizes int64
					for i, p := range live {
						ids[i] = fmt.Sprintf("%d:%d:%s", p.birth, p.size, p.key)
						sizes += p.size
						if p.die > epoch {
							_, m, e := s.headServed("b", p.key)
							if e != nil {
								t.Fatal(e)
							}
							got, e := s.readServedRange(m, 0, int64(len(p.body)))
							if e != nil || !bytes.Equal(got, p.body) {
								t.Fatal("body mismatch", p.key, e)
							}
						}
					}
					slices.Sort(ids)
					v, e := s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal(e, v.Issues)
					}
					t.Logf("corpus=%s pattern=%s epoch=%d pack_count=%d pack_bytes=%d members=%v", filepath.Base(corpus), pattern, epoch, len(live), sizes, ids)
					for _, mode := range []string{"per-pack", "birth", "global"} {
						c, next := backlog176Price(live, mode, prev[mode])
						prev[mode] = next
						a := total[mode]
						a.bytes += c.bytes
						a.read += c.read
						a.write += c.write
						total[mode] = a
						t.Logf("PRICE corpus=%s pattern=%s epoch=%d mode=%s parity_alloc=%d modeled_encode_read=%d modeled_parity_write=%d groups=%d fallback=%d", filepath.Base(corpus), pattern, epoch, mode, c.bytes, c.read, c.write, c.groups, c.fallback)
					}
					if epoch == epochs-1 {
						for _, mode := range []string{"per-pack", "birth", "global"} {
							a := total[mode]
							t.Logf("TOTAL corpus=%s pattern=%s mode=%s parity_byte_epochs=%d modeled_read=%d modeled_write=%d", filepath.Base(corpus), pattern, mode, a.bytes, a.read, a.write)
						}
					}

				}
			})
		}
	}
}
