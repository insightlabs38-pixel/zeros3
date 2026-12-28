package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestBacklogExplicitVirtualDonor2643(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("fixture"))
	var mans []manifestV1
	var bodies [][]byte
	for i := 0; i < 12; i++ {
		p := bytes.Clone(raw[:512<<10])
		for j := i * 73; j < len(p); j += 16384 {
			p[j] ^= byte(i + 1)
		}
		en, e := s.PutObject("fixture", fmt.Sprintf("history/%02d", i), p, "application/octet-stream", nil)
		must(e)
		m, e := s.readVerifiedManifest(en.manifestUUID, en.manifestSHA256)
		must(e)
		mans = append(mans, m)
		bodies = append(bodies, p)
	}
	r, e := s.AuthorityMigrate(AuthPolicy{Bucket: "fixture", Apply: true, AllowDelta: true, MinSaving: .001, MinObject: 32768, MaxDepth: 1, MaxBases: 1, Candidates: 8, Workers: 2, Order: "oldest"})
	must(e)
	s.sealSegments()
	must(s.Close())
	_, e = gcCollect(root, true)
	must(e)
	rp, e := repackStore(root, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 95, Compress: true, KeepUnchanged: true, MinBenefit: .01, Layout: layoutLocality})
	must(e)
	if !rp.LiveSetOK {
		t.Fatal(rp.Issues)
	}
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	type item struct {
		sum   [32]byte
		loc   authVLoc
		bytes []byte
	}
	var items []item
	seen := map[[32]byte]bool{}
	for i, m := range mans {
		h, e := decodeHexSHA256(m.ObjectSHA256)
		must(e)
		a, e := s.authLoad(h)
		must(e)
		if a == nil || a.Form != authFormDelta {
			continue
		}
		independent := true
		for _, b := range a.Bases {
			base, e := s.authLoad(b.SHA)
			must(e)
			if base == nil || base.Form != authFormPin {
				independent = false
			}
		}
		if !independent {
			continue
		}
		off := int64(0)
		for _, c := range m.Chunks {
			sum, e := decodeHexSHA256(c.SHA256)
			must(e)
			p := bodies[i][off : off+c.Length]
			if _, e = s.casStat(sum); e != nil && !seen[sum] {
				loc, ok := s.authVirtualIndex()[sum]
				if ok && loc.sha == h && loc.off == off && loc.ln == c.Length {
					items = append(items, item{sum, loc, bytes.Clone(p)})
					seen[sum] = true
				}
			}
			off += c.Length
		}
	}
	if len(items) == 0 {
		t.Fatal("no actual retired chunks on independently rooted delta", r)
	}
	for _, it := range items {
		v, virtual, e := s.casReadOrVirtual(it.sum)
		must(e)
		if !virtual || !bytes.Equal(v, it.bytes) {
			t.Fatal("native virtual mismatch")
		}
	}
	stock := s.newRepSource(nil, nil)
	if _, e = stock.Size(items[0].sum); e == nil {
		t.Fatal("ordinary source accepted absent physical component unexpectedly")
	}
	stock.close()
	lookup := map[[32]byte]item{}
	for _, it := range items {
		lookup[it.sum] = it
	}
	for arm := 0; arm < 2; arm++ {
		if arm == 1 {
			for _, it := range items {
				_, e = s.casWriteSum(it.sum, it.bytes)
				must(e)
			}
		}
		var elapsed time.Duration
		var nread int64
		calls := 0
		for rep := 0; rep < 3; rep++ {
			at := time.Now()
			for _, it := range items {
				src := s.newRepSource(nil, nil)
				if arm == 0 {
					src.missing = func(sum [32]byte, n int64) ([]byte, error) {
						q, ok := lookup[sum]
						if !ok || n >= 0 && n != q.loc.ln {
							return nil, fmt.Errorf("not explicit bound donor")
						}
						v, virtual, e := s.casReadVirtualAt(sum, q.loc, fmt.Errorf("missing physical component"))
						if e != nil || !virtual || sha256.Sum256(v) != sum {
							return nil, fmt.Errorf("explicit donor mismatch %v", e)
						}
						calls++
						return v, nil
					}
				}
				sz, e := src.Size(it.sum)
				must(e)
				if sz != int64(len(it.bytes)) {
					t.Fatal("size")
				}
				got := make([]byte, sz)
				n, e := src.ReadAt(it.sum, got, 0)
				must(e)
				if n != len(got) || !bytes.Equal(got, it.bytes) {
					t.Fatal("exact explicit source")
				}
				nread += int64(n)
				src.close()
			}
			elapsed += time.Since(at)
		}
		t.Logf("arm=%d exact retired actual chunks=%d byte reads=%d donor fallback calls=%d elapsed=%s", arm, len(items), nread, calls, elapsed)
	}
	for i, m := range mans {
		v, e := s.manifestBytes(m)
		must(e)
		if !bytes.Equal(v, bodies[i]) {
			t.Fatal("native original object", i)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
