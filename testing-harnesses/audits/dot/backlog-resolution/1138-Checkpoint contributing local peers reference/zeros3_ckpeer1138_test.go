package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type ckPeer1138 struct {
	*treeStore
	peers     []*treeStore
	have      []map[[32]byte]bool
	inventory map[[32]byte]chunkSum
	sent      [3]atomic.Int64
}

func (s *ckPeer1138) fetch(ctx context.Context, want []chunkSum, emit func(int, []byte) error) error {
	if s.inventory != nil {
		for _, x := range want {
			s.inventory[x.sum] = x
		}
	}
	src := append([]*treeStore{s.treeStore}, s.peers...)
	type job struct {
		i int
		x chunkSum
	}
	jobs := make([][]job, len(src))
	planned := make([]int64, len(src))
	for i, x := range want {
		k := 0
		for j, h := range s.have {
			if h[x.sum] && (k == 0 || planned[j+1] < planned[k]) {
				k = j + 1
			}
		}
		jobs[k] = append(jobs[k], job{i, x})
		planned[k] += x.n
	}
	var wg sync.WaitGroup
	errs := make([]error, len(src))
	for k, v := range jobs {
		if len(v) == 0 {
			continue
		}
		wg.Go(func() {
			req := make([]chunkSum, len(v))
			for j, q := range v {
				req[j] = q.x
			}
			errs[k] = src[k].fetch(ctx, req, func(j int, b []byte) error {
				q := v[j]
				if int64(len(b)) != q.x.n || sha256.Sum256(b) != q.x.sum {
					return fmt.Errorf("exact content")
				}
				s.sent[k].Add(q.x.n)
				return emit(q.i, b)
			})
		})
	}
	wg.Wait()
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}
func TestBacklogCKPeer1138(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1138_ROOT")
	for _, m := range []struct{ name, sha string }{{"base-qkv.safetensors", "db11b2e63335e52fee44adc7058b459926296664c92a967f429db6c61aa8fed3"}, {"instruct-qkv.safetensors", "19618577644f98fdfab8d6c2f14605f129a370927c3b1312e6f97933f1c61678"}} {
		t.Run(m.name, func(t *testing.T) {
			p := filepath.Join(root, "ckshard700-native", m.name)
			b, e := os.ReadFile(p)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != m.sha {
				t.Fatal("source", e)
			}
			ts := woven677Load(t, p)
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			host := t.TempDir()
			woven677Write(t, host, ts, 1)
			a, e := s.CheckpointSave(host, "", 0, nil, false, false)
			if e != nil {
				t.Fatal(e)
			}
			ranks := t.TempDir()
			want := woven677Write(t, ranks, ts, 8)
			current, e := s.CheckpointSave(ranks, a.Root.Tree, 0, []string{volKeyOf(a.Root.Tree, a.Root.Gen)}, false, false)
			if e != nil {
				t.Fatal(e)
			}
			rd, e := s.FileTreeOpenReader(current.Root.Tree, current.Root.Gen)
			if e != nil {
				t.Fatal(e)
			}
			if e = rd.Check(); e != nil {
				t.Fatal(e)
			}
			rd.Close()
			run := func(src *ckPeer1138, label string) TreeRestoreResult {
				out := filepath.Join(t.TempDir(), "out")
				at := time.Now()
				res, e := restoreTree(context.Background(), treeRestoreConfig{Source: src, Tree: current.Root.Tree, Gen: current.Root.Gen, Out: out})
				if e != nil {
					t.Fatal(e)
				}
				src.close()
				for k, v := range want {
					got, e := os.ReadFile(filepath.Join(out, k))
					if e != nil || !bytes.Equal(got, v) {
						t.Fatal("native restore exact", k, e)
					}
				}
				t.Logf("ckpeer1138 mode=%s inventory=%d fetched=%d ranges=%d origin=%d peer1=%d peer2=%d ns=%d", label, len(src.inventory), res.Fetched, res.Ranges, src.sent[0].Load(), src.sent[1].Load(), src.sent[2].Load(), time.Since(at).Nanoseconds())
				return res
			}
			origin := &ckPeer1138{treeStore: &treeStore{s: s}, inventory: map[[32]byte]chunkSum{}}
			prev := run(origin, "origin")
			var peers []*treeStore
			var h []map[[32]byte]bool
			for range 2 {
				p, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer p.Close()
				peers = append(peers, &treeStore{s: p})
				h = append(h, map[[32]byte]bool{})
			}
			for sum, x := range origin.inventory {
				data, _, e := s.casReadOrVirtual(sum)
				if e != nil || int64(len(data)) != x.n || sha256.Sum256(data) != sum {
					t.Fatal("inventory bytes", e)
				}
				// deterministic partial overlap; every fifth digest remains origin-only.
				if sum[0]%5 == 0 {
					continue
				}
				for j := range peers {
					if sum[1]%3 == byte(j) || sum[1]%3 == 2 {
						a, e := peers[j].s.casWrite(data)
						if e != nil || a != sum {
							t.Fatal("peer own stored bytes", e)
						}
						h[j][sum] = true
					}
				}
			}
			keys := make([][32]byte, 0, len(origin.inventory))
			for sum := range origin.inventory {
				keys = append(keys, sum)
			}
			slices.SortFunc(keys, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
			for _, sum := range keys {
				t.Logf("ckpeer1138 inventory_bytes=%d peer1=%t peer2=%t", origin.inventory[sum].n, h[0][sum], h[1][sum])
			}

			for _, count := range []int{1, 2} {
				src := &ckPeer1138{treeStore: &treeStore{s: s}, peers: peers[:count], have: h[:count], inventory: map[[32]byte]chunkSum{}}
				res := run(src, fmt.Sprint(count, " peers"))
				if res.Fetched != prev.Fetched || res.Ranges != prev.Ranges || res.Commitment != prev.Commitment {
					t.Fatal("restore plan parity")
				}
				if src.sent[0].Load()+src.sent[1].Load()+src.sent[2].Load() != origin.sent[0].Load() {
					t.Fatal("source transfer parity")
				}
			}
		})
	}
}
