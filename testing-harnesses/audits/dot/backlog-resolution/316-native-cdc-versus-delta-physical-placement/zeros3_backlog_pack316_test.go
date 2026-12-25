package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func p316Dir(t *testing.T, path, ext string) []byte {
	var out []byte
	e := filepath.WalkDir(path, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() && filepath.Ext(p) == ext {
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			if len(out)+len(b) <= 4<<20 {
				out = append(out, b...)
			}
		}
		return nil
	})
	if e != nil || len(out) == 0 {
		t.Fatal(path, e)
	}
	return out
}
func p316Panel(t *testing.T, name string, bodies [][]byte, delta bool) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for i, b := range bodies {
		if _, e = seal199Put(s, "b", fmt.Sprintf("version/%03d", i), b, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
		t.Logf("family=%s delta=%t root=%d bytes=%d sha=%x", name, delta, i, len(b), sha256.Sum256(b))
	}
	before, alloc, e := elf287Size(dir)
	if e != nil {
		t.Fatal(e)
	}
	var planned int64
	var incurred time.Duration
	var applied int
	if delta {
		cfg := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, MaxDepth: 2, MaxBases: 1, Candidates: 2, Workers: 2, MinSaving: .01, ReserveFreeBytes: 128 << 20}, Profile: "archive", Algorithm: "global", PackSmall: true}
		at := p314CPU()
		r, e := s.AuthorityOptimize(t.Context(), cfg)
		incurred = p314CPU() - at
		if e != nil || r.Failed != 0 {
			t.Fatal("native optimizer", e, r.Failed)
		}
		planned = r.Planned.ComponentBytes
		applied = r.Applied
	}
	at := p314CPU()
	if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	settle := p314CPU() - at
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	after, allocated, e := elf287Size(dir)
	if e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	packs, n, packBytes := s.packTotals()
	var codecs [256]int64
	var relative, ref int64
	var relativeN, refN int
	st := s.packSnap()
	for _, p := range st.packs {
		if p.open {
			continue
		}
		_, es, e := loadPackFile(p.path)
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range es {
			codecs[r.codec] += int64(r.stored)
			if isRefRecord(r.codec) {
				ref += int64(r.stored)
				refN++
			}
			if isRelRecord(r.codec) {
				relative += int64(r.stored)
				relativeN++
			}
		}
	}
	var cpuWhole, cpuRange time.Duration
	for i, b := range bodies {
		ent, m, e := s.headServed("b", fmt.Sprintf("version/%03d", i))
		if e != nil || ent.size != int64(len(b)) {
			t.Fatal(e)
		}
		at := p314CPU()
		r := s.openBodyReaderFor(m, byteRange{0, int64(len(b)) - 1}, false)
		h := sha256.New()
		var size int64
		for {
			p, e := r.next()
			if e == io.EOF {
				break
			}
			if e != nil {
				r.close()
				t.Fatal(e)
			}
			h.Write(p)
			size += int64(len(p))
		}
		r.close()
		cpuWhole += p314CPU() - at
		want := sha256.Sum256(b)
		if size != int64(len(b)) || !bytes.Equal(h.Sum(nil), want[:]) {
			t.Fatal("exact native whole")
		}
		at = p314CPU()
		for j := 0; j < 24; j++ {
			off := int64((i*7919 + j*131071) % len(b))
			end := min(off+4096, int64(len(b)))
			var got []byte
			if e = s.eachServed(m, off, end, func(p []byte) { got = append(got, p...) }); e != nil || !bytes.Equal(got, b[off:end]) {
				t.Fatal("exact native range", e)
			}
		}
		cpuRange += p314CPU() - at
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep proof", e, v.Issues)
	}
	t.Logf("family=%s delta=%t applied=%d optimizer_component=%d actual_pack=%d pack_records=%d packs=%d ref_records=%d ref_payload=%d relative_records=%d relative_payload=%d total_alloc=%d->%d total_logical=%d->%d optimizer_cpu=%s settle_cpu=%s whole_cpu=%s ranges_cpu=%s codec_payloads raw=%d deflate=%d static=%d", name, delta, applied, planned, packBytes, n, packs, refN, ref, relativeN, relative, alloc, allocated, before, after, incurred, settle, cpuWhole, cpuRange, codecs[packCodecRaw], codecs[packCodecDeflate], codecs[packCodecStatic])
}
func TestBacklogPack316(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, fam := range []struct {
		name, path, ext string
		versions        []string
	}{
		{"cert-manager", "ref64-structured/certmgr-crd", ".yaml", []string{"01", "03", "06"}},
		{"prometheus", "ref64-structured/promop-crd", ".yaml", []string{"01", "03", "05"}},
		{"formatjs", "ref64-structured/formatjs-locale", ".js", []string{"01", "02"}},
		{"gateway", "ref72-structured/gateway-crd", ".yaml", []string{"01", "03", "05"}},
	} {
		t.Run(fam.name, func(t *testing.T) {
			var bodies [][]byte
			for _, v := range fam.versions {
				bodies = append(bodies, p316Dir(t, filepath.Join(root, fam.path, v), fam.ext))
			}
			for _, delta := range []bool{false, true} {
				t.Run(fmt.Sprint(delta), func(t *testing.T) { p316Panel(t, fam.name, bodies, delta) })
			}
		})
	}
}
