package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func groupTomb1508(s *Store, t *testing.T, label string) {
	if e := s.agRefresh(); e != nil {
		t.Fatal(e)
	}
	x := &s.auth.ag
	x.mu.RLock()
	defer x.mu.RUnlock()
	by := map[uint64]int64{}
	byTomb := map[uint64]int64{}
	var tomb, free int64
	x.each(func(h [32]byte, l agLoc) {
		if l.kind != agTombFrame {
			return
		}
		tomb += l.n
		byTomb[l.seq] += l.n
		if len(x.older[h]) == 0 {
			if _, e := os.Stat(s.authPath(h)); os.IsNotExist(e) {
				free += l.n
				by[l.seq] += l.n
			}
		}
	})
	var total, live, stockVictimBytes, otherPotential int64
	var stockVictims, groups int
	for _, g := range x.groups {
		groups++
		total += g.size
		live += g.live
		if g.sealed && len(g.damaged) == 0 && float64(g.live) < agCompactLive*float64(g.end-agHeaderLen) {
			stockVictims++
			stockVictimBytes += g.size
		} else {
			otherPotential += by[g.seq]
		}
		t.Logf("grouptomb1508 detail phase=%s seq=%d sealed=%t bytes=%d live=%d deciding_tomb=%d no_older_or_legacy=%d", label, g.seq, g.sealed, g.size, g.live, byTomb[g.seq], by[g.seq])
	}
	t.Logf("grouptomb1508 phase=%s groups=%d physical=%d live_frame_bytes=%d tomb=%d no_older_or_legacy=%d stock_victims=%d stock_victim_bytes=%d other_potential_frame_bytes=%d", label, groups, total, live, tomb, free, stockVictims, stockVictimBytes, otherPotential)
}
func TestBacklogGroupTomb1508(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZEROS3_DF191_SOURCE"))
	if e != nil {
		t.Fatal(e)
	}
	oldW, oldE, oldT := agWanted, agExplicit, agTargetBytes
	agWanted, agExplicit, agTargetBytes = true, true, 1<<20
	defer func() { agWanted, agExplicit, agTargetBytes = oldW, oldE, oldT }()
	for _, keepEvery := range []int{1, 4, 0} {
		t.Run(fmt.Sprint(keepEvery), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			original := func(i int) []byte {
				off := i * 19371 % (len(raw) - 1024)
				d := append([]byte(nil), raw[off:off+1024]...)
				binary.LittleEndian.PutUint64(d, uint64(i))
				return d
			}
			var dead [][32]byte
			deadSet := map[[32]byte]bool{}
			ps := s.newAuthProofSet()
			for i := 0; i < 32768; i++ {
				b := original(i)
				ent, e := s.PutObject("b", fmt.Sprintf("k%04d", i), b, "", nil)
				if e != nil {
					t.Fatal(e)
				}
				m, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				p, e := chunkPieces(m)
				if e != nil {
					t.Fatal(e)
				}
				r := &authRecord{SHA: sha256.Sum256(b), Size: int64(len(b)), Gen: 1, Form: authFormPin, Pieces: p}
				if _, _, e = ps.prove(context.Background(), r, nil, 0, nil); e != nil {
					t.Fatal(e)
				}
				if e = s.authPublish(r); e != nil {
					t.Fatal(e)
				}
				if keepEvery == 0 || i%keepEvery != 0 {
					dead = append(dead, r.SHA)
					deadSet[r.SHA] = true
				}
			}
			ps.close()
			groupTomb1508(s, t, "initial")
			for i := 0; i < 32768; i++ {
				if keepEvery == 0 || i%keepEvery != 0 {
					if e = s.DeleteObject("b", fmt.Sprintf("k%04d", i)); e != nil {
						t.Fatal(e)
					}
				}
			}
			s.maintPruneHistory(0)
			// Confirm all fixture-retired identities are absent from native retained
			// namespace/history before invoking the existing native grouped retire API.
			if e = s.eachLiveManifest(nil, func(m liveMan) error {
				h, e := decodeHexSHA256(m.man.ObjectSHA256)
				if e != nil {
					return e
				}
				if deadSet[h] {
					return fmt.Errorf("retained body refused")
				}
				return nil
			}); e != nil {
				t.Fatal(e)
			}
			if e = s.authRetireMany(dead, false); e != nil {
				t.Fatal(e)
			}
			groupTomb1508(s, t, "retired")
			for pass := 0; pass < 2; pass++ {
				r, e := s.agCompact(false)
				if e != nil {
					t.Fatal(e)
				}
				t.Logf("grouptomb1508 native_compact pass=%d groups=%d bytes=%d copied=%d gross=%d tomb_dropped=%d", pass, r.Compacted, r.GroupBytes, r.BytesCopied, r.BytesReclaimed, r.TombsDropped)
				groupTomb1508(s, t, fmt.Sprintf("compact%d", pass))
				if keepEvery == 0 && pass == 0 {
					// Copy only a quiescent, fully durable owned fixture into a new
					// directory. Each child cuts the ordinary seal/rewrite path.
					for _, cut := range []string{hookAGSealed, hookAGCopied, hookAGUnlinked} {
						dst := filepath.Join(t.TempDir(), "cut-store")
						if er := os.CopyFS(dst, os.DirFS(dir)); er != nil {
							t.Fatal("fixture copy", er)
						}
						cmd := exec.Command(os.Args[0], "-test.run", "^TestBacklogGroupTomb1508Child$", "-test.timeout=2m")
						cmd.Env = append(os.Environ(), "ZEROS3_1508_CUT_STORE="+dst, "ZEROS3_1508_CUT_POINT="+cut)
						out, er := cmd.CombinedOutput()
						ee, ok := er.(*exec.ExitError)
						if !ok || ee.ExitCode() != 79 {
							t.Fatalf("expected exact cut %s: %v %s", cut, er, out)
						}
						recovered, er := OpenStore(dst)
						if er != nil {
							t.Fatal("recover", cut, er)
						}
						for _, h := range dead {
							r, er := recovered.authLoad(h)
							if er != nil || r != nil {
								t.Fatalf("cut %s retired record visible: %v", cut, er)
							}
						}
						vv, er := recovered.Verify(true)
						if er != nil || !vv.OK() {
							t.Fatal("cut deep", cut, er, vv.Issues)
						}
						if _, er = recovered.agCompact(false); er != nil {
							t.Fatal("cut converge", cut, er)
						}
						if er = recovered.Close(); er != nil {
							t.Fatal(er)
						}
						t.Logf("grouptomb1508 process cut %s exact retired/deep/reopen and convergence PASS", cut)
					}
				}
			}
			live, _, e := s.agLive()
			if e != nil || len(live) != 32768-len(dead) {
				t.Fatal("exact live group", len(live), e)
			}
			for _, h := range dead {
				if r, e := s.authLoad(h); e != nil || r != nil {
					t.Fatal("retired state", e)
				}
			}
			if keepEvery == 0 {
				s.auth.ag.mu.RLock()
				groups := len(s.auth.ag.groups)
				decided := s.auth.ag.decided()
				s.auth.ag.mu.RUnlock()
				if groups != 0 || decided != 0 {
					t.Fatalf("all retired group remains: groups=%d decided=%d", groups, decided)
				}
				fresh := original(40000)
				m, er := s.PutObject("b", "after-reap", fresh, "", nil)
				if er != nil {
					t.Fatal(er)
				}
				manifest, er := s.readVerifiedManifest(m.manifestUUID, m.manifestSHA256)
				if er != nil {
					t.Fatal(er)
				}
				pieces, er := chunkPieces(manifest)
				if er != nil {
					t.Fatal(er)
				}
				proof := s.newAuthProofSet()
				rec := &authRecord{SHA: sha256.Sum256(fresh), Size: int64(len(fresh)), Gen: 1, Form: authFormPin, Pieces: pieces}
				if _, _, er = proof.prove(context.Background(), rec, nil, 0, nil); er != nil {
					t.Fatal(er)
				}
				proof.close()
				if er = s.authPublish(rec); er != nil {
					t.Fatal(er)
				}
				_, got, er := s.GetObject("b", "after-reap")
				if er != nil || !bytes.Equal(got, fresh) {
					t.Fatal("new content after reap", er)
				}
			}
			if keepEvery > 0 {
				for i := 0; i < 32768; i += keepEvery * 17 {
					_, b, e := s.GetObject("b", fmt.Sprintf("k%04d", i))
					if e != nil || !bytes.Equal(b, original(i)) {
						t.Fatal("exact live body", i, e)
					}
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep", e, v.Issues)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			v, e = s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("reopen", e, v.Issues)
			}
		})
	}
}

func TestBacklogGroupTomb1508Child(t *testing.T) {
	dir := os.Getenv("ZEROS3_1508_CUT_STORE")
	point := os.Getenv("ZEROS3_1508_CUT_POINT")
	if dir == "" {
		t.Skip("child process only")
	}
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	testHook = func(p string) {
		if p == point {
			os.Exit(79)
		}
	}
	if _, e = s.agCompact(false); e != nil {
		t.Fatal(e)
	}
	t.Fatal("cut hook was not reached", point)
}
