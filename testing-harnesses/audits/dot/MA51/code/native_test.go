package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func ma51Donor(t testing.TB, authentic bool) (*authLab, [32]byte, []byte) {
	t.Helper()
	l := newAuthLab(t)
	var v [][]byte
	if authentic {
		root := os.Getenv("MA51_FIXTURES")
		if root == "" {
			t.Skip("MA51_FIXTURES missing")
		}
		n, e := os.ReadFile(filepath.Join(root, "nginx.tar"))
		if e != nil {
			t.Fatal(e)
		}
		a, e := os.ReadFile(filepath.Join(root, "lua.tar"))
		if e != nil {
			t.Fatal(e)
		}
		seed := append(bytes.Clone(n[7013:7013+4500000]), a[:901344]...)
		for i := range 4 {
			a := bytes.Clone(seed)
			for j := 1603 + i*11; j < len(a); j += 32003 {
				a[j] ^= byte(i + 83)
			}
			v = append(v, a)
		}
	} else {
		v = authHistory(5128, 4, 3_800_000)
	}
	for j, x := range v {
		l.put(fmt.Sprintf("wire/v%02d", j), x)
	}
	r := l.migrate(AuthPolicy{AllowDelta: true, Strategy: "forced", Workers: 1, PriceCurrentStorage: true, MinSaving: .01})
	if r.Admitted < 2 {
		t.Fatalf("need real delta admissions %+v", r)
	}
	l.reclaim()
	for j := len(v) - 1; j >= 1; j-- {
		sha := sha256.Sum256(v[j])
		z, e := l.s.authLoad(sha)
		if e != nil {
			t.Fatal(e)
		}
		if z != nil && z.Form == authFormDelta && len(z.Bases) > 0 {
			return l, sha, v[j]
		}
	}
	t.Fatal("no donor delta")
	return nil, [32]byte{}, nil
}
func ma51ReadBody(t *testing.T, s *Store, sha [32]byte, v []byte) {
	t.Helper()
	scan := s.newAuthScanCtx()
	defer scan.close()
	body, _, e := scan.body(sha, 0, 1)
	mustOK(t, e)
	for _, off := range []int{0, 173, 52381, len(v) - 3338} {
		n := min(4161, len(v)-off)
		b := make([]byte, n)
		m, e := body.ReadAt(b, int64(off))
		if e != nil && e != io.EOF {
			t.Fatal(e)
		}
		if m != n || !bytes.Equal(b, v[off:off+n]) {
			t.Fatalf("imported ranged bytes differ at %d", off)
		}
	}
	b := make([]byte, len(v))
	n, e := body.ReadAt(b, 0)
	if e != nil && e != io.EOF {
		t.Fatal(e)
	}
	if n != len(v) || !bytes.Equal(b, v) || sha256.Sum256(b) != sha {
		t.Fatal("durable imported body differs")
	}
}
func TestMA51NativeFrames(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	for _, group := range []bool{false, true} {
		t.Run(fmt.Sprint(group), func(t *testing.T) {
			if group {
				b9Grouped(t, 64<<10)
			} else {
				authLegacyLayout(t)
			}
			src, sha, body := ma51Donor(t, group)
			r, e := src.s.authLoad(sha)
			mustOK(t, e)
			order, e := src.s.authClosureOrder(sha, nil)
			mustOK(t, e)
			wire, e := src.s.planAuthorityClosure(order, nil)
			mustOK(t, e)
			var full bytes.Buffer
			mustOK(t, src.s.ExportAuthorityClosureFor(sha, src.s.AuthorityCaps(), nil, &full))
			if wire.size != int64(full.Len()) {
				t.Fatalf("wire size %d actual %d", wire.size, full.Len())
			}
			for _, thin := range []bool{false, true} {
				destDir := t.TempDir()
				dst, e := OpenStore(destDir)
				mustOK(t, e)
				var frame []byte
				if thin {
					for _, base := range r.Bases {
						var p bytes.Buffer
						mustOK(t, src.s.ExportAuthorityClosure(base.SHA, &p))
						mustOK(t, dst.ImportAuthorityClosure(&p))
					}
					has := func(id [32]byte) bool { r, e := dst.authLoad(id); mustOK(t, e); return r != nil }
					var p bytes.Buffer
					mustOK(t, src.s.ExportAuthorityClosureThin(sha, has, &p))
					frame = p.Bytes()
					if len(frame) >= full.Len() {
						t.Fatalf("expected real thin savings %d vs %d", len(frame), full.Len())
					}
				} else {
					frame = full.Bytes()
				}
				mustOK(t, dst.ImportAuthorityClosure(bytes.NewReader(frame)))
				mustOK(t, dst.Close())
				dst, e = OpenStore(destDir)
				mustOK(t, e)
				ma51ReadBody(t, dst, sha, body)
				mustOK(t, dst.Close())
				t.Logf("MA51NATIVE grouped=%t thin=%t records=%d frame=%d head=%x content=%x", group, thin, len(order), len(frame), sha256.Sum256(frame), sha)
			}
		})
	}
}
func BenchmarkMA51NativeImport(b *testing.B) {
	if authCommitHook != nil {
		g1Exempt.Store(true)
		b.Cleanup(func() { g1Exempt.Store(false) })
	}
	src, sha, _ := ma51Donor(b, true)
	var frame bytes.Buffer
	if e := src.s.ExportAuthorityClosure(sha, &frame); e != nil {
		b.Fatal(e)
	}
	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		dir := b.TempDir()
		dst, e := OpenStore(dir)
		if e != nil {
			b.Fatal(e)
		}
		b.StartTimer()
		if e := dst.ImportAuthorityClosure(bytes.NewReader(frame.Bytes())); e != nil {
			b.Fatal(e)
		}
		b.StopTimer()
		if e := dst.Close(); e != nil {
			b.Fatal(e)
		}
		b.StartTimer()
	}
}
