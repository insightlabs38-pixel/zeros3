package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

type row976 struct {
	sum            [32]byte
	n              int64
	born, cl, last int
}
type pack976 struct {
	rows              []*row976
	born, last        int
	logical, physical int64
}

func actualLive976(t *testing.T, s *Store) map[[32]byte]bool {
	t.Helper()
	v := map[[32]byte]bool{}
	if e := s.eachLiveManifest(nil, func(m liveMan) error {
		for _, r := range m.man.Chunks {
			id, e := decodeHexSHA256(r.SHA256)
			if e != nil {
				return e
			}
			v[id] = true
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	return v
}
func map976(rows []*row976, lives []map[[32]byte]bool, epoch, k int, adaptive bool) []int {
	out := make([]int, 8)
	for i := range out {
		out[i] = i % k
	}
	if !adaptive || epoch < 2 {
		return out
	}
	type cluster struct {
		cls     []int
		w, dead []float64
	}
	cs := make([]cluster, 8)
	for i := range cs {
		cs[i] = cluster{[]int{i}, make([]float64, epoch), make([]float64, epoch)}
	}
	// Past-only actual liveness observation at the cut immediately preceding new writes.
	var death float64
	for _, r := range rows {
		if r.born >= epoch {
			continue
		}
		cs[r.cl].w[r.born] += float64(r.n)
		if !lives[epoch-1][r.sum] {
			cs[r.cl].dead[r.born] += float64(r.n)
			death += float64(r.n)
		}
	}
	if death == 0 {
		return out
	}
	distance := func(a, b cluster) float64 {
		var z float64
		for j, w := range a.w {
			v := b.w[j]
			if w+v == 0 {
				continue
			}
			z += math.Abs(w*b.dead[j]-v*a.dead[j]) / (w + v) * math.Pow(.85, float64(epoch-1-j))
		}
		return z
	}
	for len(cs) > k {
		best := math.Inf(1)
		x, y := 0, 1
		for i := range cs {
			for j := i + 1; j < len(cs); j++ {
				d := distance(cs[i], cs[j])
				if d < best {
					best, x, y = d, i, j
				}
			}
		}
		a, b := &cs[x], cs[y]
		a.cls = append(a.cls, b.cls...)
		for i := range a.w {
			a.w[i] += b.w[i]
			a.dead[i] += b.dead[i]
		}
		cs = append(cs[:y], cs[y+1:]...)
	}
	for i, c := range cs {
		for _, cl := range c.cls {
			out[cl] = i
		}
	}
	return out
}
func price976(t *testing.T, s *Store, rows []*row976, lives []map[[32]byte]bool, k int, mode string, target int64) {
	t.Helper()
	var packs []pack976
	for ep := 0; ep < 12; ep++ {
		var groups [][]*row976
		groups = make([][]*row976, k)
		m := map976(rows, lives, ep, k, mode == "adaptive")
		for _, r := range rows {
			if r.born == ep {
				groups[m[r.cl]] = append(groups[m[r.cl]], r)
			}
		}
		if mode == "oracle" { // retrospective upper-bound comparator, not causal placement
			groups = [][]*row976{}
			var p []*row976
			for _, r := range rows {
				if r.born == ep {
					p = append(p, r)
				}
			}
			slices.SortStableFunc(p, func(a, b *row976) int { return a.last - b.last })
			groups = append(groups, p)
		}
		for _, g := range groups {
			for at := 0; at < len(g); {
				end := at
				var n int64
				for end < len(g) && (end == at || n+g[end].n+packRecordHeaderSize+packIndexEntrySize <= target) {
					n += g[end].n + packRecordHeaderSize + packIndexEntrySize
					end++
				}
				builder, e := s.newPackBuilder(tierHot, nil, end-at)
				if e != nil {
					t.Fatal(e)
				}
				last := ep
				for _, r := range g[at:end] {
					b, e := s.casRead(r.sum)
					if e != nil || int64(len(b)) != r.n || sha256.Sum256(b) != r.sum {
						t.Fatal("actual native source record", e)
					}
					builder.Add(r.sum, b)
					last = max(last, r.last)
				}
				path, _, e := builder.Finish()
				if e != nil {
					t.Fatal(e)
				}
				info, entries, e := verifyPackFile(path)
				if e != nil || len(entries) != end-at {
					t.Fatal("actual native scratch pack proof", e)
				}
				fi, e := os.Stat(path)
				if e != nil || fi.Size() != info.size {
					t.Fatal(e)
				}
				packs = append(packs, pack976{g[at:end], ep, last, fi.Size(), fi.Sys().(*syscall.Stat_t).Blocks * 512})
				if e = os.Remove(path); e != nil {
					t.Fatal(e)
				}
				at = end
			}
		}
	}
	// Durable independent analysis rows: exact native pack allocated size
	// and conservative observed lifetime, no inferred parity or GC.
	tracePath := filepath.Join(os.Getenv("ZEROS3_BACKLOG_976_ROOT"), "lifegrain976-study", "pack-geometry.tsv")
	tf, e := os.OpenFile(tracePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		t.Fatal(e)
	}
	for idx, p := range packs {
		if _, e = fmt.Fprintf(tf, "%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", t.Name(), mode, target, idx, p.born, p.last, p.logical, p.physical, len(p.rows)); e != nil {
			tf.Close()
			t.Fatal(e)
		}
	}
	if e = tf.Close(); e != nil {
		t.Fatal(e)
	}
	var bytes, allocated, epochBytes, deadEpoch, carry int64
	for _, p := range packs {
		bytes += p.logical
		allocated += p.physical
		epochBytes += p.physical * int64(p.last-p.born+1)
		for j := p.born; j <= p.last; j++ {
			var live, dead int64
			for _, r := range p.rows {
				if lives[j][r.sum] {
					live += r.n
				} else {
					dead += r.n
				}
			}
			deadEpoch += dead
			if dead > 0 && live > 0 {
				carry += live
			}
		}
	}
	t.Logf("placement mode=%s streams=%d target=%d packs=%d bytes=%d allocated=%d conservative_allocated_byte_epochs=%d dead_payload_byte_epochs=%d mixed_live_one_step_carry_sum=%d", mode, k, target, len(packs), bytes, allocated, epochBytes, deadEpoch, carry)
}
func TestBacklogLifeGrain976(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_976_ROOT")
	var source [][]byte
	for _, p := range []string{
		filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"),
		filepath.Join(root, "elf116-corpus/rg-14.1.1.elf"),
		"/tmp/zs-ts528-corpus/4.0.8.tgz", "/tmp/zs-sqlite445-corpus/p4096-0.sqlite",
	} {
		b, e := os.ReadFile(p)
		if e != nil || len(b) < 1<<20 {
			t.Fatal(p, e)
		}
		source = append(source, b)
		t.Logf("source=%s sha=%x bytes=%d", filepath.Base(p), sha256.Sum256(b), len(b))
	}
	for _, drift := range []bool{false, true} {
		t.Run(fmt.Sprint(drift), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			var rows []*row976
			seen := map[[32]byte]*row976{}
			due := map[string]int{}
			var lives []map[[32]byte]bool
			durations := []int{1, 2, 3, 5, 8, 2, 6, 4}
			put := func(key string, body []byte, ep, cl, death int) {
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
				var entry *objectEntry
				if e == nil {
					entry, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
				m, _, e := s.readManifestSHA(entry.manifestUUID, entry.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				for _, r := range m.Chunks {
					id, e := decodeHexSHA256(r.SHA256)
					if e != nil {
						t.Fatal(e)
					}
					if seen[id] == nil {
						row := &row976{id, r.Length, ep, cl, ep}
						seen[id] = row
						rows = append(rows, row)
					}
				}
				due[key] = death
			}
			var snapshot string
			for ep := 0; ep <= 20; ep++ {
				for key, when := range due {
					if when == ep {
						if e = s.DeleteObject("b", key); e != nil {
							t.Fatal(e)
						}
						delete(due, key)
					}
				}
				keep := 0
				plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
				if e != nil {
					t.Fatal(e)
				}
				if e = s.ApplyHistoryPrune(&plan); e != nil {
					t.Fatal(e)
				}
				if drift && ep == 10 && snapshot != "" {
					if e = s.deleteSnapshot(snapshot); e != nil {
						t.Fatal(e)
					}
				}
				if ep < 12 {
					for j := 0; j < 4; j++ {
						for cl := 0; cl < 8; cl++ {
							body := source[(cl+j)%len(source)]
							off := (ep*1234567 + cl*8191 + j*65537) % (len(body) - (64 << 10))
							b := body[off : off+64<<10]
							d := durations[cl]
							if drift && ep >= 6 {
								d = durations[(cl+3)%8]
							}
							dueAt := ep + d + (j % 2)
							put(fmt.Sprintf("stream/%02d/%02d-%02d", cl, ep, j), b, ep, cl, dueAt)
							if (ep+j+cl)%7 == 0 {
								alias := (cl + 3) % 8
								put(fmt.Sprintf("stream/%02d/alias-%02d-%02d-%02d", alias, ep, cl, j), b, ep, alias, ep+durations[alias]+1)
							}
						}
					}
				}
				if drift && ep == 4 {
					es, e := s.captureSnapshotEntries("b", "stream/00")
					if e != nil || len(es) == 0 {
						t.Fatal("actual snapshot drift", e)
					}
					snapshot = newUUIDv7()
					if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snapshot, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: es}); e != nil {
						t.Fatal(e)
					}
				}
				l := actualLive976(t, s)
				lives = append(lives, l)
				for id := range l {
					r := seen[id]
					if r == nil {
						t.Fatal("untracked native live digest")
					}
					r.last = ep
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal("actual native deep", e, v.Issues)
				}
			}
			if len(due) != 0 || len(lives[len(lives)-1]) != 0 {
				t.Fatal("final complete native liveness")
			}
			resurrect := 0
			for _, r := range rows {
				for j := r.born + 1; j <= r.last; j++ {
					if lives[j][r.sum] && !lives[j-1][r.sum] {
						resurrect++
						break
					}
				}
			}
			t.Logf("native_trace drift=%t records=%d epochs=%d resurrected=%d", drift, len(rows), len(lives), resurrect)
			for _, target := range []int64{64 << 10, 256 << 10, 512 << 10, 2 << 20} {
				price976(t, s, rows, lives, 1, "arrival", target)
				price976(t, s, rows, lives, 4, "fixed", target)
				price976(t, s, rows, lives, 4, "adaptive", target)
			}
		})
	}
}
