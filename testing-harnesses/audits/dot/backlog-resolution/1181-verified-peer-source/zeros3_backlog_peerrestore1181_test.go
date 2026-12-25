package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type localPeer1181 struct {
	mu                   sync.Mutex
	capacity, used, peak int64
	rows                 map[[32]byte][]byte
	order                [][32]byte
}

func (p *localPeer1181) add(k [32]byte, b []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := int64(len(b))
	if n > p.capacity || n == 0 || p.rows[k] != nil {
		return
	}
	for p.used+n > p.capacity && len(p.order) > 0 {
		a := p.order[0]
		p.order = p.order[1:]
		p.used -= int64(len(p.rows[a]))
		delete(p.rows, a)
	}
	p.rows[k] = bytes.Clone(b)
	p.order = append(p.order, k)
	p.used += n
	p.peak = max(p.peak, p.used)
}
func (p *localPeer1181) get(c chunkSum) []byte {
	p.mu.Lock()
	defer p.mu.Unlock()
	b := p.rows[c.sum]
	if int64(len(b)) != c.n {
		return nil
	}
	return bytes.Clone(b)
}

type peerSource1181 struct {
	*treeStore
	earlier                  []*localPeer1181
	own                      *localPeer1181
	origin, peer, rangeBytes atomic.Int64
}

func (s *peerSource1181) fetch(ctx context.Context, want []chunkSum, emit func(int, []byte) error) error {
	var miss []chunkSum
	var order []int
	for i, c := range want {
		if e := ctx.Err(); e != nil {
			return e
		}
		var b []byte
		for _, p := range s.earlier {
			if b = p.get(c); b != nil {
				break
			}
		}
		if b == nil {
			miss = append(miss, c)
			order = append(order, i)
			continue
		}
		if int64(len(b)) != c.n || sha256.Sum256(b) != c.sum {
			return fmt.Errorf("local exact chunk")
		}
		s.peer.Add(c.n)
		s.own.add(c.sum, b)
		if e := emit(i, b); e != nil {
			return e
		}
	}
	return s.treeStore.fetch(ctx, miss, func(i int, b []byte) error {
		c := miss[i]
		if int64(len(b)) != c.n || sha256.Sum256(b) != c.sum {
			return fmt.Errorf("native source exact chunk")
		}
		s.origin.Add(c.n)
		s.own.add(c.sum, b)
		return emit(order[i], b)
	})
}
func (s *peerSource1181) render(ctx context.Context, r *FileTreeRoot, path string, off int64, p []byte) error {
	if e := s.treeStore.render(ctx, r, path, off, p); e != nil {
		return e
	}
	s.rangeBytes.Add(int64(len(p)))
	return nil
}
func TestBacklogPeerRestore1181(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1181_ROOT")
	for _, fixture := range []struct{ name, sum string }{{"base", "db11b2e63335e52fee44adc7058b459926296664c92a967f429db6c61aa8fed3"}, {"instruct", "19618577644f98fdfab8d6c2f14605f129a370927c3b1312e6f97933f1c61678"}} {
		t.Run(fixture.name, func(t *testing.T) {
			path := filepath.Join(root, "ckshard700-native", fixture.name+"-qkv.safetensors")
			raw, e := os.ReadFile(path)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != fixture.sum {
				t.Fatal("source", e)
			}
			tensors := woven677Load(t, path)
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			full := t.TempDir()
			woven677Write(t, full, tensors, 1)
			a, e := s.CheckpointSave(full, "", 0, nil, false, false)
			if e != nil {
				t.Fatal(e)
			}
			shards := t.TempDir()
			want := woven677Write(t, shards, tensors, 4)
			// Preserve a genuine native ordinary shared file beside the woven shards.
			extra, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"))
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(extra)) != "4d4a1dfb12f6459d594a1c5edfe3e7bb67669f2b744de7f4355a7f9ee61bd38e" {
				t.Fatal("ordinary source", e)
			}
			want["source.go"] = extra
			if e = os.WriteFile(filepath.Join(shards, "source.go"), extra, 0600); e != nil {
				t.Fatal(e)
			}
			b, e := s.CheckpointSave(shards, a.Root.Tree, 0, []string{volKeyOf(a.Root.Tree, a.Root.Gen)}, false, false)
			if e != nil {
				t.Fatal(e)
			}
			rr, e := s.FileTreeOpenReader(b.Root.Tree, b.Root.Gen)
			if e != nil {
				t.Fatal(e)
			}
			if !rr.root.woven {
				t.Fatal("woven owner geometry")
			}
			if e = rr.Check(); e != nil {
				t.Fatal(e)
			}
			rr.Close()
			for _, mix := range []string{"all", "selected-first"} {
				for _, capacity := range []int64{0, 512 << 10, 4 << 20} {
					t.Run(fmt.Sprintf("%s/cache=%d", mix, capacity), func(t *testing.T) {
						var earlier []*localPeer1181
						for host := 0; host < 4; host++ {
							p := &localPeer1181{capacity: capacity, rows: make(map[[32]byte][]byte)}
							source := &peerSource1181{treeStore: &treeStore{s: s}, earlier: earlier, own: p}
							dst := filepath.Join(t.TempDir(), "restore")
							keep := func(k string) bool { return true }
							if mix == "selected-first" && host < 2 {
								keep = func(k string) bool { return k == "source.go" || k == fmt.Sprintf("rank-%05d.safetensors", host) }
							}
							// Native helper filenames are checked against actual known paths; use sorted rank order.
							if mix == "selected-first" && host < 2 {
								keys := make([]string, 0, 4)
								for k := range want {
									if k != "source.go" {
										keys = append(keys, k)
									}
								}
								// sort without dependency
								for i := range keys {
									for j := i + 1; j < len(keys); j++ {
										if keys[j] < keys[i] {
											keys[j], keys[i] = keys[i], keys[j]
										}
									}
								}
								chosen := keys[host]
								keep = func(k string) bool { return k == "source.go" || k == chosen }
							}
							start := time.Now()
							res, e := restoreTree(context.Background(), treeRestoreConfig{Source: source, Tree: b.Root.Tree, Gen: b.Root.Gen, Out: dst, Files: keep})
							elapsed := time.Since(start)
							source.close()
							if e != nil {
								t.Fatal(e)
							}
							if res.Commitment != fmt.Sprintf("%x", b.Root.commit) {
								t.Fatal("root commitment")
							}
							for k, x := range want {
								z, e := os.ReadFile(filepath.Join(dst, k))
								if keep(k) {
									if e != nil || !bytes.Equal(z, x) {
										t.Fatal("exact selected output", k, e)
									}
								} else if !os.IsNotExist(e) {
									t.Fatal("unselected path", k, e)
								}
							}
							if p.peak > capacity {
								t.Fatal("bounded cache")
							}
							t.Logf("peer1181 model=%s mix=%s cap=%d host=%d origin=%d peer=%d ranges=%d fetched=%d peak=%d wall_ns=%d", fixture.name, mix, capacity, host, source.origin.Load(), source.peer.Load(), source.rangeBytes.Load(), res.Fetched, p.peak, elapsed.Nanoseconds())
							earlier = append(earlier, p)
						}
					})
				}
			}
			vr, e := s.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal("deep", e, vr.Issues)
			}
		})
	}
}
