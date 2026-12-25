package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

var backlogZN7Chunk563 = int64(authZN7ReadChunk)

func TestBacklogZN7Cache563(t *testing.T) {
	defer func() { backlogZN7Chunk563 = authZN7ReadChunk }()
	src := os.Getenv("ZEROS3_BACKLOG_556_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	type fixture struct {
		name, key string
		raw       []byte
		sha       [32]byte
	}
	var fs []fixture
	for _, p := range []struct{ name, key string }{{"base-subset.safetensors", "series"}, {"instruct-subset.safetensors", "series"}, {"different-layout.safetensors", "other"}} {
		raw, e := os.ReadFile(filepath.Join(src, p.name))
		if e != nil {
			t.Fatal(e)
		}
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", p.key, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		fs = append(fs, fixture{p.name, p.key, raw, sha256.Sum256(raw)})
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "newest", Workers: 1, AllowDelta: true, AllowRep: true, MaxDepth: 3}, Profile: "archive", FastReencode: true, Locality: []int{32}}
	r, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil || r.Failed != 0 {
		t.Fatal(e, r.Failed)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
		t.Fatal(e)
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("actual native deep", e, v.Issues)
	}
	var selected []fixture
	for _, f := range fs {
		rec, e := s.authLoad(f.sha)
		if e != nil {
			t.Fatal(e)
		}
		if rec == nil {
			t.Logf("fixture=%s no native authority record", f.name)
			continue
		}
		ctx := s.newAuthCtx()
		is := rec.Form == authFormDelta && authZN7IsContainer(ctx, rec)
		ctx.close()
		t.Logf("fixture=%s actual_form=%d selected_ZN7=%v bytes=%d", f.name, rec.Form, is, len(f.raw))
		if is {
			selected = append(selected, f)
		}
	}
	if len(selected) == 0 {
		t.Log("No actual native ZN7 selected; no direct-cache economics claimed")
		return
	}
	for _, f := range selected {
		t.Run(f.name, func(t *testing.T) {
			for _, pattern := range []string{"local-hot", "two-region"} {
				for _, arm := range []struct {
					name   string
					chunk  int
					direct bool
				}{{"retained-1MiB", 1 << 20, false}, {"retained-4MiB", 4 << 20, false}, {"retained-8MiB", 8 << 20, false}, {"direct-window", 4 << 20, true}} {
					backlogZN7Chunk563 = int64(arm.chunk)
					s.SetWindowCache(0)
					var ctxs []*authCtx
					var bodies []*authZN7Body
					for i := 0; i < 4; i++ {
						c := s.newAuthCtx()
						body, _, e := c.body(f.sha, int64(len(f.raw)), 1)
						if e != nil {
							t.Fatal(e)
						}
						b, ok := body.(*authZN7Body)
						if !ok {
							t.Fatal("actual selected authority body changed")
						}
						b.directRange = arm.direct
						ctxs = append(ctxs, c)
						bodies = append(bodies, b)
					}
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for i := 0; i < 16; i++ {
						for k, b := range bodies {
							off := int64(32768 + (i%4)*4096 + k*8192)
							if pattern == "two-region" && i%2 == 1 {
								off += int64(len(f.raw)) / 2
							}
							if off+4096 > int64(len(f.raw)) {
								off = int64(len(f.raw)) - 4096
							}
							out := make([]byte, 4096)
							n, e := b.ReadAt(out, off)
							if e != nil || n != len(out) || !bytes.Equal(out, f.raw[off:off+4096]) {
								t.Fatal("exact actual native body", arm.name, off, e)
							}
						}
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&z)
					retained := 0
					for _, b := range bodies {
						retained += cap(b.buf)
					}
					t.Logf("actual_ZN7=%s pattern=%s arm=%s independent_bodies=%d reads=%d retained_body_bytes=%d allocated=%d heap_alloc_after=%d wall=%s", f.name, pattern, arm.name, len(bodies), 64, retained, z.TotalAlloc-a.TotalAlloc, z.HeapAlloc, elapsed)
					for _, c := range ctxs {
						c.close()
					}
				}
			}
			// Distinct actual served-range path: its normal native context may
			// retain shared decoded output windows, unlike explicit authCtx probes.
			var sm *servedManifest
			_, head, e := s.headServed("b", f.key)
			if e != nil {
				t.Fatal(e)
			}
			if head.man.ObjectSHA256 == fmt.Sprintf("%x", f.sha) {
				sm = head
			} else {
				hs, _, e := s.ListVersions("b", f.key)
				if e != nil {
					t.Fatal(e)
				}
				for _, h := range hs {
					m, e := s.servedManifest(h.manifestUUID, h.manifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					if m.man.ObjectSHA256 == fmt.Sprintf("%x", f.sha) {
						sm = m
						break
					}
				}
			}
			if sm == nil {
				t.Fatal("actual selected manifest missing")
			}
			for _, budget := range []int64{0, 4 << 20, 16 << 20} {
				s.SetWindowCache(0)
				s.SetWindowCache(budget)
				before := s.WindowCacheStats()
				at := time.Now()
				for i := 0; i < 32; i++ {
					off := int64(32768 + 4096*(i%4))
					if i >= 16 {
						off += int64(len(f.raw)) / 2
					}
					got, e := s.readServedRange(sm, off, off+4096)
					if e != nil || !bytes.Equal(got, f.raw[off:off+4096]) {
						t.Fatal("actual served native range", off, e)
					}
				}
				after := s.WindowCacheStats()
				t.Logf("actual_served_ZN7=%s window_budget=%d reads=32 hits=%d misses=%d wall=%s", f.name, budget, after.Hits-before.Hits+after.SpanHits-before.SpanHits, after.Misses-before.Misses+after.SpanMisses-before.SpanMisses, time.Since(at))
			}
			s.SetWindowCache(0)

		})
	}
	// Ordinary native served path, all current/history complete original verification.
	for _, f := range fs {
		if f.key == "other" {
			ent, m, e := s.headServed("b", f.key)
			if e != nil || ent.size != int64(len(f.raw)) {
				t.Fatal(e)
			}
			b, e := s.readServedRange(m, 0, ent.size)
			if e != nil || !bytes.Equal(b, f.raw) {
				t.Fatal("exact unrelated actual original", e)
			}
		} else if f.name == "instruct-subset.safetensors" {
			ent, m, e := s.headServed("b", f.key)
			if e != nil || ent.size != int64(len(f.raw)) {
				t.Fatal(e)
			}
			b, e := s.readServedRange(m, 0, ent.size)
			if e != nil || !bytes.Equal(b, f.raw) {
				t.Fatal("exact current original", e)
			}
		} else {
			hs, _, e := s.ListVersions("b", f.key)
			if e != nil {
				t.Fatal(e)
			}
			found := false
			for _, h := range hs {
				m, e := s.servedManifest(h.manifestUUID, h.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				b, e := s.readServedRange(m, 0, m.man.TotalLength)
				if e != nil {
					t.Fatal(e)
				}
				if bytes.Equal(b, f.raw) {
					found = true
				}
			}
			if !found {
				t.Fatal(fmt.Sprintf("missing exact history %s", f.name))
			}
		}
	}
	v, e = s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep final", e, v.Issues)
	}
}
